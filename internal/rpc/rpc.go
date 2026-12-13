// Package rpc связывает имена методов в Protobuf с обработчиками PickMe2.
package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	pb "github.com/bypara/PickMe2/internal/gen/pickme/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

// Data хранит JSON-поля формы или ответа.
type Data = map[string]any

// Problem содержит только безопасное для клиента описание ошибки.
type Problem struct {
	Status  int               `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// Error возвращает текст ошибки без полей запроса.
func (p *Problem) Error() string { return p.Message }

// Fail задаёт публичную ошибку обработчика.
func Fail(code int, message string) *Problem {
	return &Problem{Status: code, Code: strings.ToLower(strings.ReplaceAll(http.StatusText(code), " ", "_")), Message: message}
}

var codesByHTTP = map[int]codes.Code{400: codes.InvalidArgument, 401: codes.Unauthenticated, 403: codes.PermissionDenied, 404: codes.NotFound, 409: codes.AlreadyExists, 413: codes.OutOfRange, 422: codes.FailedPrecondition, 429: codes.ResourceExhausted, 503: codes.Unavailable, 504: codes.DeadlineExceeded}

func encodeError(err error) error {
	var problem *Problem
	if !errors.As(err, &problem) {
		return status.Error(codes.Unavailable, "")
	}
	data, _ := json.Marshal(problem)
	return status.Error(codesByHTTP[problem.Status], string(data))
}

// Public скрывает сетевые и внутренние ошибки от клиента.
func Public(err error) *Problem {
	var problem *Problem
	if errors.As(err, &problem) {
		return problem
	}
	st := status.Convert(err)
	if st.Code() == codes.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) {
		return Fail(504, "Истекло время ожидания.")
	}
	for httpCode, c := range codesByHTTP {
		if st.Code() == c && json.Unmarshal([]byte(st.Message()), &problem) == nil && problem != nil && problem.Code != "" {
			problem.Status = httpCode
			return problem
		}
	}
	return Fail(503, "Сервис временно недоступен.")
}

// Clients переиспользует по одному каналу на каждый сервис.
type Clients map[string]*grpc.ClientConn

// Call выполняет именованный RPC. Бинарные данные идут вне JSON.
func (c Clients) Call(ctx context.Context, service, method, id string, input Data, photo []byte) (Data, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		out := metadata.MD{}
		for _, k := range []string{"session", "flow", "ip"} {
			out.Set(k, md.Get(k)...)
		}
		ctx = metadata.NewOutgoingContext(ctx, out)
	}
	fields, err := structpb.NewStruct(input)
	if err != nil {
		return nil, err
	}
	req := &pb.Request{Id: id, Fields: fields, Photo: photo}
	resp := new(pb.Response)
	path := "/pickme.v1." + strings.ToUpper(service[:1]) + service[1:] + "Service/" + method
	if err = c[service].Invoke(ctx, path, req, resp); err != nil {
		return nil, Public(err)
	}
	data := resp.Data.AsMap()
	if resp.Photo != nil {
		data["_photo"] = resp.Photo
		data["_mime"] = resp.ContentType
	}
	return data, nil
}

// Handler обрабатывает запрос после проверки имени метода по дескриптору.
type Handler func(context.Context, string, string, Data, []byte) (Data, error)

// Register добавляет только RPC выбранного сервиса. Имена берутся из сгенерированного контракта.
func Register(server *grpc.Server, service string, handle Handler) {
	services := pb.File_pickme_v1_services_proto.Services()
	for i := 0; i < services.Len(); i++ {
		def := services.Get(i)
		if !strings.EqualFold(string(def.Name()), service+"Service") {
			continue
		}
		desc := grpc.ServiceDesc{ServiceName: string(def.FullName()), HandlerType: (*any)(nil)}
		for j := 0; j < def.Methods().Len(); j++ {
			name := string(def.Methods().Get(j).Name())
			desc.Methods = append(desc.Methods, grpc.MethodDesc{MethodName: name, Handler: func(srv any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
				req := new(pb.Request)
				if err := decode(req); err != nil {
					return nil, err
				}
				invoke := func(ctx context.Context, _ any) (any, error) {
					data, err := handle(ctx, name, req.Id, req.Fields.AsMap(), req.Photo)
					if err != nil {
						return nil, encodeError(err)
					}
					result := &pb.Response{}
					if photo, ok := data["_photo"].([]byte); ok {
						result.Photo = photo
						result.ContentType, _ = data["_mime"].(string)
						delete(data, "_photo")
						delete(data, "_mime")
					}
					// Приводим даты, вложенные массивы и числовые типы драйвера к типам JSON.
					raw, err := json.Marshal(data)
					if err != nil {
						return nil, encodeError(err)
					}
					var obj Data
					if err = json.Unmarshal(raw, &obj); err != nil {
						return nil, encodeError(err)
					}
					result.Data, err = structpb.NewStruct(obj)
					return result, err
				}
				if interceptor == nil {
					return invoke(ctx, req)
				}
				return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + desc.ServiceName + "/" + name}, invoke)
			}})
		}
		server.RegisterService(&desc, handle)
		return
	}
	panic("missing protobuf service: " + service)
}

package platform

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
)

// MaxRPC учитывает запас на метаданные при передаче фото в 5 МиБ.
const MaxRPC = 6 << 20

// Identity загружает сертификат только текущего контейнера и общий открытый корень.
func Identity() (*tls.Config, error) {
	pair, err := tls.LoadX509KeyPair("/identity/cert", "/identity/key")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile("/identity/ca")
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		return nil, errors.New("invalid CA")
	}
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{pair}, RootCAs: roots, ClientCAs: roots, ClientAuth: tls.RequireAndVerifyClientCert}, nil
}

// Dial проверяет DNS-имя сервиса по его сертификату.
func Dial(cfg *tls.Config, name string) (*grpc.ClientConn, error) {
	c := cfg.Clone()
	c.ServerName = name
	return grpc.NewClient("passthrough:///"+name+":9090", grpc.WithTransportCredentials(credentials.NewTLS(c)), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(MaxRPC)))
}

// Caller получает имя отправителя из проверенного сертификата.
func Caller(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return ""
	}
	info, ok := p.AuthInfo.(credentials.TLSInfo)
	if !ok || len(info.State.VerifiedChains) == 0 {
		return ""
	}
	names := info.State.VerifiedChains[0][0].DNSNames
	if len(names) != 1 {
		return ""
	}
	return names[0]
}

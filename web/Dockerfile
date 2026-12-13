FROM swaggerapi/swagger-ui:v5.31.0 AS docs
FROM nginx:1.30.8-alpine
COPY --from=docs /usr/share/nginx/html/swagger-ui-bundle.js* /opt/docs/
COPY --from=docs /usr/share/nginx/html/swagger-ui.css /opt/docs/
COPY docs.html /opt/docs/index.html

FROM devopsfaith/krakend:2.5

# Copy configuration
COPY config/krakend.json /etc/krakend/krakend.json
COPY config/jwk.json /etc/krakend/jwk.json

# Copy certificates for mTLS
COPY certs/ca.crt /etc/krakend/certs/ca.crt
COPY certs/gateway.crt /etc/krakend/certs/gateway.crt
COPY certs/gateway.key /etc/krakend/certs/gateway.key

EXPOSE 8080 8443

CMD ["run", "-c", "/etc/krakend/krakend.json"]

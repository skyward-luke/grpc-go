#! /usr/bin/env bash

# shortcut for grpcurl with tls conf

grpcurl \
-authority a.test.example.com \
-cacert ../data/x509/ca_cert.pem \
-cert ../data/x509/client_cert.pem \
-key ../data/x509/client_key.pem \
"$@"
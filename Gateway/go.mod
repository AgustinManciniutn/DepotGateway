module gateway-server

go 1.23.3

require gateway-domain v0.0.0

replace gateway-domain => ../Domain/

replace gateway-core => ../Core/

require github.com/gorilla/websocket v1.5.3

replace gateway-application => ../Application/

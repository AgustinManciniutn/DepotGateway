module gateway-server

go 1.23.3

require gateway-domain v0.0.0
replace gateway-domain => ../Domain/

require gateway-application v0.0.0
replace gateway-application => ../Application/

require gateway-core v0.0.0
replace gateway-core => ..\Core\

require Globals v0.0.0
replace Globals => ..\Globals\

require github.com/gorilla/websocket v1.5.3

require github.com/google/wire v0.6.0 // indirect

require	golang.org/x/time v0.8.0 // indirect
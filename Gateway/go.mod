module gateway-server

go 1.23.3

require gateway-domain v0.0.0

replace gateway-domain => ../Domain/

require gateway-core v0.0.0

replace gateway-core => ../Core/

require gateway-application v0.0.0

require github.com/google/wire v0.6.0 // indirect

replace gateway-application => ../Application/

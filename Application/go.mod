module gateway-application

go 1.23.3

require gateway-core v0.0.0

replace gateway-core => ..\Core\

require Globals v0.0.0

replace Globals => ..\Globals\

require golang.org/x/time v0.8.0
package main

import (
	"fmt"
	"gateway-core/IServices"
	"gateway-domain/Constants"
	"gateway-server/ConfigurationManager"
	"github.com/google/wire"
)

func main() {
	fmt.Println("Hello World")
	fmt.Println(ApiConstants.Policies.WebPolicy) // This should work if Domain is defined as shown
	var config = ConfigurationManager.GetConfiguration()
	fmt.Println(config.API.BaseURL) // This should work if Domain is defined as shown

}

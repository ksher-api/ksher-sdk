/*
@Time   : 2019-05-17 10:51
@Author : apei
@Desc   :
*/

package main

import (
	"KsherPaySDK_go/src/KsherGO"
	"fmt"
	"io/ioutil"
	//"strings"
	//"time"
)

const appId = "mch12345"

var privateKey = []byte(`
-----BEGIN RSA PRIVATE KEY-----
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
-----END RSA PRIVATE KEY-----
`)

func main() {
	// Ksher public key: please contact Ksher to get it
	publicKey, err := ioutil.ReadFile("ksher_pubkey.pem")
	if err != nil {
		panic(err)
	}
	client := KsherGO.New(appId, privateKey, publicKey)
	// Create a new scanner that reads from the console
	// scanner := bufio.NewScanner(os.Stdin)

	mch_order_no := KsherGO.GetTimeStamp()

	// fmt.Print("total_fee: ")
	// var total_fee int
	// fmt.Scanln(&total_fee)
	total_fee := 100

	// fmt.Print("channel: ")
	// scanner.Scan()
	// channel := scanner.Text()
	channel := "promptpay"

	response, err := client.NativePay(mch_order_no, "THB", channel, total_fee)
	if err != nil {
		fmt.Println("NativePay error:", err.Error())
	} else {
		fmt.Println("NativePay success:", response)
	}

	// response, err := client.GatewayOrderQuery("20230324183042886198")
	// fmt.Println("eeee")
	// if err != nil {
	// 	fmt.Println("QuickPay error:", err.Error())
	// } else {
	// 	fmt.Println("QuickPay success:", response)
	// }

	fmt.Println(" - merchant_info")
	merchant_infoResponse, err := client.MerchantInfo()
	if err != nil {
		fmt.Println("error:", err.Error())
	} else {
		fmt.Printf("type of response is %T\n", merchant_infoResponse)
		fmt.Printf("response, %v\n", merchant_infoResponse)

	}

}

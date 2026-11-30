// Fixture: the operation schemas of github.com/aws/aws-sdk-go-v2/service/sesv2@v1.80.2 schemas/schemas.go.

package schemas

var CreateConfigurationSet = smithy.NewSchema(smithy.ShapeID{
	Namespace: "com.amazonaws.sesv2",
	Name:      "CreateConfigurationSet",
}, smithy.ShapeTypeOperation, 0, &smithytraits.HTTP{Method: "POST",
	URI:  "/v2/email/configuration-sets",
	Code: 200})

var CreateConfigurationSetRequest = smithy.NewSchema(smithy.ShapeID{
	Namespace: "com.amazonaws.sesv2",
	Name:      "CreateConfigurationSetRequest",
}, smithy.ShapeTypeStructure, 0)

var GetAccount = smithy.NewSchema(smithy.ShapeID{
	Namespace: "com.amazonaws.sesv2",
	Name:      "GetAccount",
}, smithy.ShapeTypeOperation, 0, &smithytraits.HTTP{Method: "GET",
	URI:  "/v2/email/account",
	Code: 200})

var GetMessageInsights = smithy.NewSchema(smithy.ShapeID{
	Namespace: "com.amazonaws.sesv2",
	Name:      "GetMessageInsights",
}, smithy.ShapeTypeOperation, 0, &smithytraits.HTTP{Method: "GET",
	URI:  "/v2/email/insights/{MessageId}",
	Code: 200})

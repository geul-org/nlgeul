//ff:type feature=parse type=model
//ff:what Name — one candidate of a part: its kind (주격, 꾸밈, 열쇠, 맺음, 수, 열 …) and its form (가, 은, 체언, 십진, 경로 …; "" when the kind says it all)
package parse

type Name struct {
	Kind string
	Form string
}

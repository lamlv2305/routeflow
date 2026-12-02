package expand

import "routeflow/internal/model"

// AddRPCOK appends an "OK" response when the root frame of an RPC handler has a
// non-error return. Only the handler's own steps count, not its callees.
func AddRPCOK(f *Frame, resps []model.Response) []model.Response {
	if f == nil || !okReturn(f.Steps) {
		return resps
	}
	for _, r := range resps {
		if r.Label == "OK" {
			return resps
		}
	}
	return append(resps, model.Response{Label: "OK"})
}

func okReturn(steps []*XStep) bool {
	for _, x := range steps {
		if x.Step.Kind == model.StepReturn && !x.Step.IsErr {
			return true
		}
		if okReturn(x.Then) || okReturn(x.Else) || okReturn(x.Body) {
			return true
		}
		for _, c := range x.Cases {
			if okReturn(c.Body) {
				return true
			}
		}
	}
	return false
}

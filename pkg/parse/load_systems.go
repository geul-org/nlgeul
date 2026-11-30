//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what loadSystems — the table of systems read: each row's system (one of SystemNames; - is no system) for its kind and form (add); a system not of the set, a kind and form written twice and an open kind written twice are errors
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func loadSystems(rows []data.Row) (systemSet, error) {
	out := systemSet{pairs: map[Name]string{}, open: map[string]string{}}
	for _, row := range rows {
		if _, err := row.Pick(0, SystemNames); err != nil {
			return systemSet{}, err
		}
		if err := out.add(row); err != nil {
			return systemSet{}, err
		}
	}
	return out, nil
}

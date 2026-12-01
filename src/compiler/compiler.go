package compiler

import "github.com/vcokltfre/aoc26/src/retriever"

func Compile(source string, ret *retriever.Retriever) ([]*retriever.TokenLocation, error) {
	toks := []*retriever.TokenLocation{}

	for _, c := range source {
		loc, err := ret.GetTokenLocation(string(c))
		if err != nil {
			return nil, err
		}
		toks = append(toks, loc)
	}

	return toks, nil
}

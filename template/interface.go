package template

import "strings"

// Interface is the data used to generate a mock for some interface.
type Interface struct {
	Comments Comments
	Methods  []Method
	// Name is the name of the original interface.
	Name string
	// StructName is the chosen name for the struct that will implement the interface.
	StructName   string
	TemplateData TemplateData
	TypeParams   []TypeParam
}

func NewInterface(
	name string,
	structName string,
	typeParams []TypeParam,
	methods []Method,
	templateData TemplateData,
	comments Comments,
) Interface {
	return Interface{
		Name:         name,
		StructName:   structName,
		TypeParams:   typeParams,
		Methods:      methods,
		TemplateData: templateData,
		Comments:     comments,
	}
}

func (m Interface) TypeConstraintTest() string {
	if len(m.TypeParams) == 0 {
		return ""
	}
	s := "["
	for idx, param := range m.TypeParams {
		if idx != 0 {
			s += ", "
		}
		s += param.Name()
		s += " "
		s += param.TypeString()
	}
	s += "]"
	return s
}

func (m Interface) TypeConstraint() string {
	if len(m.TypeParams) == 0 {
		return ""
	}
	s := "["
	for idx, param := range m.TypeParams {
		if idx != 0 {
			s += ", "
		}
		s += param.Name()
		s += " "
		s += param.TypeString()
	}
	// In a type declaration, a lone type parameter with a pointer constraint
	// such as [T *int] is parsed as an array length. The trailing comma
	// keeps it a type parameter list.
	if len(m.TypeParams) == 1 && strings.HasPrefix(m.TypeParams[0].TypeString(), "*") {
		s += ","
	}
	s += "]"
	return s
}

func (m Interface) TypeInstantiation() string {
	if len(m.TypeParams) == 0 {
		return ""
	}
	s := "["
	for idx, param := range m.TypeParams {
		if idx != 0 {
			s += ", "
		}
		s += param.Name()
	}
	s += "]"
	return s
}

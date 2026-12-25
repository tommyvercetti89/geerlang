package main

type expr interface{ at() int }

type spot struct{ line int }

func (s spot) at() int { return s.line }

type (
	int_lit struct {
		spot
		value int64
	}
	float_lit struct {
		spot
		value float64
	}
	bool_lit struct {
		spot
		value bool
	}
	none_lit struct{ spot }
	text_lit struct {
		spot
		raw   bool // r"..."
		parts []text_part
	}
	name_expr struct {
		spot
		name string
	}
	list_lit struct {
		spot
		items []expr
	}
	map_lit struct {
		spot
		keys, values []expr
	}
	record_lit struct {
		spot
		names  []string
		values []expr
	}
	unary struct {
		spot
		op string
		x  expr
	}
	binary struct {
		spot
		op   string
		l, r expr
	}
	compare struct {
		spot
		ops []string
		xs  []expr
	}
	range_expr struct {
		spot
		from, to expr
	}
	index_expr struct {
		spot
		x, i expr
	}
	field_expr struct {
		spot
		x    expr
		name string
	}
	lambda_lit struct { // fn(x): x + 1
		spot
		params []string
		body   expr
	}
	call_expr struct {
		spot
		callee expr
		args   []expr
	}
)

// text_part is either plain text or an expression to show.
type text_part struct {
	text string
	x    expr
}

type stmt interface{ at() int }

type (
	assign_stmt struct {
		spot
		target expr
		value  expr
		aug    bool // written as x += 1; value is then the whole x + 1
	}
	expr_stmt struct {
		spot
		x expr
	}
	if_stmt struct {
		spot
		conds  []expr
		blocks [][]stmt
		other  []stmt
	}
	for_stmt struct {
		spot
		names []string
		over  expr // for names in over
		cond  expr // for cond; nil together with over means forever
		body  []stmt
	}
	break_stmt    struct{ spot }
	continue_stmt struct{ spot }
	return_stmt   struct {
		spot
		value expr
	}
)

type fn_decl struct {
	spot
	name     string
	params   []string
	defaults []expr // nil where a value has to be given
	body     []stmt
	locals   map[string]bool // every name the function gives a value to
	used     bool
	unit     *unit
}

type program struct {
	fns   map[string]*fn_decl
	order []*fn_decl
	body  []stmt
}

// unit is one .geer file. Files next to each other use each other by name.
type unit struct {
	name  string
	main  bool
	index int
	prog  *program
	uses  map[string]*unit
	top   *version // the lines outside every function
	final flow     // what has a value when the file has run
}

// label is how the file appears in messages and in the Go code.
func (u *unit) label() string {
	if u.main {
		return ""
	}
	return u.name
}

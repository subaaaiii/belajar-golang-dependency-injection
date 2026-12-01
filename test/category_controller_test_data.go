package test

type tests struct {
	test   string
	name   string
	id     string
	code   int
	status string
}

var testUpdateData = []tests{
	{
		test:   "Success",
		name:   "ada",
		id:     "1",
		code:   200,
		status: "OK",
	}, {
		test:   "Bad request",
		name:   "",
		id:     "1",
		code:   400,
		status: "BAD REQUEST",
	}, {
		test:   "Not found",
		name:   "ada",
		id:     "22",
		code:   404,
		status: "NOT FOUND",
	},
}
var testDeleteData = []tests{
	{
		test:   "Not found",
		id:     "22",
		code:   404,
		status: "NOT FOUND",
	},
	{
		test:   "wrong id",
		id:     "wrong",
		code:   500,
		status: "INTERNAL SERVER ERROR",
	},
	{
		test:   "Success",
		id:     "1",
		code:   200,
		status: "OK",
	},
}
var testGetData = []tests{
	{
		test:   "Not found",
		id:     "22",
		code:   404,
		status: "NOT FOUND",
	},
	{
		test:   "wrong id",
		id:     "wrong",
		code:   500,
		status: "INTERNAL SERVER ERROR",
	},
	{
		test:   "Success",
		id:     "1",
		code:   200,
		status: "OK",
	},
}

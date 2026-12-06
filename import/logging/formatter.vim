vim9script


export interface Formatter
	def Format(log_params: dict<any>): string
	def StackIsExpected(): bool
endinterface


class JsonFormatter implements Formatter
	def Format(log_params: dict<any>): string
		return json_encode(log_params)
	enddef

	def StackIsExpected(): bool
		return false
	enddef
endclass


export class StringFormatter implements Formatter
	var _str_format: string = ""

	def new(str_format: string = "")
		if str_format != ""
			this._str_format = str_format
		endif
	enddef

	def Format(log_params: dict<any>): string
		return printf("%s || %s || %s || %s || %s\n", log_params["timestamp"], log_params["level"], log_params["filepath"], log_params["line"], log_params["message"])
	enddef

	def StackIsExpected(): bool
		return false
	enddef

endclass

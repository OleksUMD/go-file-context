vim9script


export interface Formatter
	def Format(log_params: dict<any>): string
endinterface


export class JsonFormatter implements Formatter
	def Format(log_params: dict<any>): string
		return json_encode(log_params)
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
		return printf(
			"%s || %s || %s || %s ||",
			log_params["timestamp"],
			log_params["level"],
			log_params["message"],
			log_params["extra"]
		)
	enddef
endclass

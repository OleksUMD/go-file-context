vim9script

import "./formatter.vim" as log_formatter
import "./handlers.vim" as log_handlers


export class Logger
	var _handler: log_handlers.Handler
	var _formatter: log_formatter.Formatter

	def new()
		this._handler = log_handlers.StandardHandler.new()
		this._formatter = log_formatter.StringFormatter.new()
	enddef

	def SetFormatter(formatter: log_formatter.Formatter)
		this._formatter = formatter
	enddef

	def SetHandler(handler: log_handlers.Handler)
		this._handler = handler
	enddef

	def PayloadParams(line_number: number, filepath: string, msg: string, params: dict<any> = {}): dict<any>
		var result: dict<any> = {}
		result["timestamp"] = strftime('%Y-%m-%d %H:%M:%S%z')
		result["filepath"] = filepath
		result["line"] = line_number
		result["message"] = msg
		result["extra"] = params
		return result
	enddef

	def _Proceed(level: log_handlers.LogLevel): bool
		return this._handler.Proceed(level)
	enddef

	def Level(): string
		return this._handler.GetLevel().name
	enddef

	def SetLevel(level: log_handlers.LogLevel)
		this._handler.SetLevel(level)
	enddef

	def _RetrieveStack(stack_string: string): dict<any>
		return {}
	enddef

	def _Handle(level: log_handlers.LogLevel, msg: string, params: dict<any>)
    # echomsg expand("<script>")
    # echomsg expand("<stack>")
    # echomsg expand("<slnum>")
    # echomsg expand("<sflnum>")
		var log_params: dict<any> = this.PayloadParams(1, "none", msg, params)
		log_params["level"] = level.name
		if !this._formatter.StackIsExpected()
			var stack: dict<any> = this._RetrieveStack(expand("<stack>"))
		endif
		var payload: string = this._formatter.Format(log_params)
		this._handler.Handle(payload)
	enddef

	def Debug(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.DEBUG)
			return
		endif
		this._Handle(log_handlers.LogLevel.DEBUG, msg, params)
	enddef

	def Info(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.INFO)
			return
		endif
		this._Handle(log_handlers.LogLevel.INFO, msg, params)
	enddef

	def Warn(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.WARNING)
			return
		endif
		this._Handle(log_handlers.LogLevel.WARNING, msg, params)
	enddef

	def Error(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.ERROR)
			return
		endif
		this._Handle(log_handlers.LogLevel.ERROR, msg, params)
	enddef

	def Critical(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.CRITICAL)
			return
		endif
		this._Handle(log_handlers.LogLevel.CRITICAL, msg, params)
	enddef
endclass

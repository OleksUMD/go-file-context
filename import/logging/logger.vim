vim9script

import "./formatter.vim" as log_formatter
import "./handlers.vim" as log_handlers


export class Logger
	var _handler: log_handlers.Handler
	var _formatter: log_formatter.Formatter

	def new(level: string)
		var _log_level = log_handlers.LogLevelByName(level)
		this._handler = log_handlers.StandardHandler.new(_log_level)
		this._formatter = log_formatter.StringFormatter.new()
	enddef

	def SetFormatter(formatter: log_formatter.Formatter)
		this._formatter = formatter
	enddef

	def SetHandler(handler: log_handlers.Handler)
		this._handler = handler
	enddef

	def _CleanExtra(extra: dict<any>): dict<any>
		# convert everything into strings because json_encode function
		# very limited in encoding
		var result: dict<any> = {}
		for [key, val] in items(extra)
			var tval = type(val)
			if tval != v:t_string && tval != v:t_float && tval != v:t_number && tval != v:t_none && tval != v:t_list
				result[key] = string(val)
			else
				result[key] = val
			endif
		endfor
		return result
	enddef

	def PayloadParams(msg: string, params: dict<any> = {}): dict<any>
		var result: dict<any> = {}
		result["timestamp"] = strftime('%Y-%m-%d %H:%M:%S%z')
		result["message"] = msg
		result["extra"] = this._CleanExtra(params)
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

	def _RetrieveStack(stack_string: string): string
    var stack_list: list<string> = stack_string->split('\.\.')
		if len(stack_list) >= 3
			# the last 2 methods in the stack is always from logger iteself
			# so skip them
			stack_list = stack_list[ : len(stack_list) - 3 ]
			return join(stack_list, ' --> ')
		endif
		return ''
	enddef

	def _Handle(level: log_handlers.LogLevel, msg: string, params: dict<any>, add_stack: bool = false)
    # echomsg expand("<script>")
    # echomsg expand("<slnum>")
    # echomsg expand("<sflnum>")
		var log_params: dict<any> = this.PayloadParams(msg, params)
		log_params["level"] = level.name
		if add_stack
			log_params["extra"]["stack"] = this._RetrieveStack(expand("<stack>"))
		endif
		var payload: string = this._formatter.Format(log_params)
		this._handler.Handle(payload)
	enddef

	def Debug(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.DEBUG)
			return
		endif
		this._Handle(log_handlers.LogLevel.DEBUG, msg, params, true)
	enddef

	def Info(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.INFO)
			return
		endif
		this._Handle(log_handlers.LogLevel.INFO, msg, params, false)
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
		this._Handle(log_handlers.LogLevel.ERROR, msg, params, true)
	enddef

	def Critical(msg: string, params: dict<any> = {})
		if !this._Proceed(log_handlers.LogLevel.CRITICAL)
			return
		endif
		this._Handle(log_handlers.LogLevel.CRITICAL, msg, params, true)
	enddef
endclass


var CurrentLogger: Logger

export def SetLogger(logger: Logger)
	CurrentLogger = logger
enddef


export def GetLogger(): Logger
	return CurrentLogger
enddef

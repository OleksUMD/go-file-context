vim9script

export enum LogLevel
    DEBUG,
    INFO,
    WARNING,
    ERROR,
    CRITICAL

endenum


export interface Handler
    def Handle(entry: string)
    def SetLevel(level: LogLevel)
    def GetLevel(): LogLevel
    def Proceed(level: LogLevel): bool
endinterface


abstract class AbstractLogHandler implements Handler
    var _level: LogLevel = LogLevel.DEBUG

    abstract def Handle(entry: string)

    def SetLevel(level: LogLevel)
        this._level = level
    enddef

    def GetLevel(): LogLevel
        return this._level
    enddef

    def Proceed(level: LogLevel): bool
      return this._level.ordinal <= level.ordinal
    enddef
endclass


# TODO: implement file handler
export class FileHandler extends AbstractLogHandler
    var _log_file: string

    def new(level: LogLevel, log_file: string)
        this._log_file = log_file
    enddef

    def Handle(entry: string)
        # writefile(entry, this._log_file)
        # TODO: think about writing logs through the server rather than
        # the vim writefile
    enddef
endclass


export class StandardHandler extends AbstractLogHandler
    def new(level: LogLevel)
        this._level = level
    enddef

    def Handle(entry: string)
        if this._level.ordinal >= LogLevel.ERROR.ordinal
            echohl ErrorMsg | echomsg entry | echohl None
            return
        endif
        echomsg entry
    enddef
endclass


export def LogLevelByName(name: string): LogLevel
    var lookup: string = toupper(trim(name))
    for item in LogLevel.values
        if item.name == lookup
          return item
        endif
    endfor
    throw "unknown LogLevel -> '" .. lookup .. "'"
enddef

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

    def new(log_file: string)
        this._log_file = log_file
    enddef

    def Handle(entry: string)
    enddef
endclass

export class StandardHandler extends AbstractLogHandler
    def Handle(entry: string)
        echomsg entry
    enddef
endclass

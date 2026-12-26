vim9script

import "../utils/uuidgen.vim" as uuid
import '../logging/logger.vim'

var JOB: job = null_job
var CHANNEL_ID: channel = null_channel
var CALLBACKS: dict<func> = {}

var CLIENT_ID: string = uuid.GenerateUuid4()


export def ValidateServerResponse(msg: string): dict<any>
    var log: logger.Logger = logger.GetLogger()
    var response: dict<any>
    try
        response = json_decode(msg)
    catch
        log.Error(
            $"[RPC Error]: Cannot decode server message -> {v:exception}:{v:throwpoint}"
        )
        return {}
    endtry

    if has_key(response, 'error') && !empty(response.error)
        log.Error( $"[RPC Error]: Server Response Error -> {response.error}: ")
        return {}
    endif

    if !has_key(response, 'id') || !has_key(response, 'result')
        log.Error($"[RPC Error]: Invalid server response format -> {msg}")
        return {}
    endif

    var rpc_id = $"{response.id}"
    if !uuid.IsValidUuid4(rpc_id)
        log.Error("[RPC Error]: RPC Server sent invalid uuid ID")
        return {}
    endif

    if !has_key(CALLBACKS, rpc_id)
        log.Error($"[Callback Error]: There is no callback for the ID -> {response.id}")
        return {}
    endif

    return response
enddef


# Channel response processor
def OnChannelMessage(ch: channel, msg: string)
    var response = ValidateServerResponse(msg)
    if empty(response)
        return
    endif

    var CallbackFunc = CALLBACKS[response.id]

    CallbackFunc(response.result)
    remove(CALLBACKS, response.id)
enddef


def OnError(ch: channel, msg: string)
    if tolower(g:vim_gcp_plugin_log_level) == "error" && g:vim_gcp_show_server_logs
        echohl ErrorMsg
        echom "[Server Stderr]: " .. msg
        echohl None
    endif
enddef


def OnExit(job: job, status: number)
    if status != 0
        echohl ErrorMsg
        echom "[Server Error] JRPC server stopped with an error"
        echohl None
        return
    endif
    echom "[Server INFO] JRPC server stopped. call :RestartServer command or reload the Vim"
enddef


export def StartJob()

    if job_status(JOB) == 'run'
        return
    endif

    var log: logger.Logger = logger.GetLogger()
    var plugin_root = expand('<script>:p:h:h:h')
    var platform_exec = has('win32') || has('win64') ? '.exe' : ''
    var binary_path = plugin_root .. '/bin/jrpc_server' .. platform_exec

    if !executable(binary_path)
        log.Error("[Server Error]: Go server executable not found! '{binary_path}'")
        return
    endif

    var jobOptions: dict<any> = {
        mode: 'nl',
        drop: 'never',
        out_cb: OnChannelMessage,
        err_cb: OnError,
        exit_cb: OnExit
    }

    # start server
    var cmd: list<any> = [
        binary_path,
        "-max_parsers",
        g:vim_gcp_plugin_max_parsers,
        "-log_format",
        g:vim_gcp_plugin_log_format,
        "-log_level",
        g:vim_gcp_plugin_log_level,
        "-log_output",
        g:vim_gcp_plugin_log_output,
        "-log_max_filesize",
        g:vim_gcp_plugin_log_max_filesize,
        "-log_max_lifespan",
        g:vim_gcp_plugin_log_max_lifespan,
        "-log_backup_count",
        g:vim_gcp_plugin_log_backup_count,
    ]
    JOB = job_start(cmd, jobOptions)
    CHANNEL_ID = job_getchannel(JOB)
enddef


export def StopJob()
    # Check if job exists and running
    if JOB != null_job && job_status(JOB) == 'run'
        # job_stop sends SIGTERM to the server process
        job_stop(JOB)
    endif
enddef


export def SendRPCRequest(id: string, method: string, params: dict<any>, Callback: func)
    # :id: is a valid UUIDv4 string
    # :method: is a function that exists on the server side
    # :params: is what the function is expected as incoming arguments
    # :Callback: is a function to process the response from JRPC server
    var log: logger.Logger = logger.GetLogger()

    if CHANNEL_ID == null_channel || ch_status(CHANNEL_ID) != 'open'
        log.Error("[RPC Error]: RPC channel is not open")
        return
    endif

    if !uuid.IsValidUuid4(id)
        log.Error("[RPC Error]: RPC emmiter recieved invalid uuid ID")
        return
    endif

    var request: dict<any> = {
        jsonrpc: "2.0",
        method: method,
        params: params,
        id: id
    }
    try
        SendRequest(request)
    catch
        log.Error("[RPC Error]: Failed to send rpc request: " .. v:exception)
        return
    endtry
    # track each request to server by an uuidv4 ID
    CALLBACKS[id] = Callback
enddef


def SendRequest(request: dict<any>)
    var payload: string = json_encode(request) .. "\n"
    ch_sendraw(CHANNEL_ID, payload)
enddef

export def GetJobInfo(): dict<any>
    return job_info(JOB)
enddef

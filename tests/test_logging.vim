vim9script

import '../import/logging/handlers.vim' as log_handlers


def g:Test_LogLevelByName()
	assert_equal(log_handlers.LogLevel.ERROR, log_handlers.LogLevelByName('ERROR'))
	# test case insensitivity
	assert_equal(log_handlers.LogLevel.DEBUG, log_handlers.LogLevelByName('deBUG'))
enddef


def g:Test_UnknownLogLevelThrows()
	var caught: string = ''
	try
		log_handlers.LogLevelByName('unknown')
	catch
		caught = v:exception
	endtry
	assert_match('unknown LogLevel', caught)
enddef

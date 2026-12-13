vim9script

var out: list<string> = []

export def Out(line: string)
	add(out, line)
enddef

def IsValid(strname: string, patt: string): bool
	if matchstr(strname, patt) != ''
		return true
	endif
	return false
enddef

def IsTestName(name: string): bool
	return IsValid(name, '^Test_')
enddef

def IsTestFileName(name: string): bool
	return IsValid(name, '^test_')
enddef

export def MakeTestFile(name: string): string
	if matchstr(name, '\.vim$') != ''
		return name
	endif
	return name .. '.vim'
enddef

export def GetTestFromEnv(env_var: string): list<string>
	var filename: string = ''
	var testname: string = ''

	if empty(env_var)
		return [filename, testname]
	endif

	if matchstr(env_var, '\.vim$') != ''
		return [env_var, testname]
	endif

	var tests_to_run: list<string> = env_var->split('\.')
	if len(tests_to_run) == 1
		var name: string = tests_to_run[0]
		var res: list<string> = IsTestName(name) ? ['', name] : [MakeTestFile(name), '']
		return res
	elseif len(tests_to_run) == 2 && IsTestFileName(tests_to_run[0]) && IsTestName(tests_to_run[1])
		return [MakeTestFile(tests_to_run[0]), tests_to_run[1]]
	else
		Out('Invalid value of the TEST environment variable: ' .. env_var)
	endif
	return [filename, testname]
enddef

export def PrintTestsResult()
	writefile(out, has('win32') ? 'CON' : '/dev/stdout', 'S')
enddef

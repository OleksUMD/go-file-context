vim9script

import "./helpers.vim" as test_helpers

var parent_dir = expand('<script>:p:h')

var [test_file, test_name] = test_helpers.GetTestFromEnv($TEST)

if empty(test_file)
	test_file = 'test_*.vim'
endif

var passed = 0
var failed = 0

for file in sort(glob(parent_dir .. '/' .. test_file, false, true))
	test_helpers.Out('== ' .. fnamemodify(file, ':t'))
	execute 'source' fnameescape(file)

	var names = getcompletion('Test_', 'function')
	->map((_, name) => substitute(name, '(.*$', '', ''))

	for name in names
		if !empty(test_name) && name != test_name
			continue
		endif
		v:errors = []
		try
			call(name, [])
		catch
			add(v:errors, 'Uncaught exception: ' .. v:exception)
		endtry

		if empty(v:errors)
			passed += 1
			test_helpers.Out(' PASS ' .. name)
		else
			failed += 1
			test_helpers.Out(' FAIL ' .. name)
			for err in v:errors
				test_helpers.Out('    ' .. err)
			endfor
		endif

		execute 'delfunction g:' .. name
	endfor
endfor

test_helpers.Out($'{passed} passed, {failed} failed')
test_helpers.PrintTestsResult()

if failed > 0
	cquit
else
	qall!
endif

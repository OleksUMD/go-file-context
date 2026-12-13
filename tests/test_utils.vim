vim9script

import '../import/utils/uuidgen.vim' as uuid


def g:Test_GeneratedUUIDsAreValid()
	for _ in range(10)
		var id = uuid.GenerateUuid4()
		assert_true(uuid.IsValidUuid4(id), $'invalid uuid generated: {id}')
	endfor
enddef


def g:Test_UuidValidatorRejectsBadInput()
	assert_false(uuid.IsValidUuid4(''))
	assert_false(uuid.IsValidUuid4('not-a-uuid'))
	# invalid version
	assert_false(uuid.IsValidUuid4('123e4567-e89b-12d3-a456-426614174000'))
	# the same but with valid version
	assert_true(uuid.IsValidUuid4('123e4567-e89b-42d3-a456-426614174000'))
enddef

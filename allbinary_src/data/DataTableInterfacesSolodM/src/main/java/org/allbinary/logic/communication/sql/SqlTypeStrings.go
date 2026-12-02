// Generated Code Do Not Modify
// jpackage org.allbinary.logic.communication.sql
// jclass SqlTypeStrings extends Object
// jfield SqlTypeStrings CHAR_COLUMN INT_COLUMN MAX_SIZE SIXTY_SIZE NOT_NULL ONE_SIZE TWO_SIZE THREE_SIZE SIX_SIZE ELEVEN_SIZE TWELVE_SIZE ONE_KB_CHAR_COLUMN MAX_CHAR_COLUMN MAX_CHAR_COLUMN_NOT_NULL SIXTY_CHAR_COLUMN_NOT_NULL ONE_CHAR_COLUMN_NOT_NULL SIX_CHAR_COLUMN_NOT_NULL TWELVE_CHAR_COLUMN_NOT_NULL TWO_INT_NOT_NULL THREE_INT_NOT_NULL FOUR_INT_NOT_NULL MAX_INT_NOT_NULL MAX_INT_UNSIGNED MAX_INT_UNSIGNED_NOT_NULL MAX_BIG_INT_NOT_NULL MAX_BIG_INT_UNSIGNED MAX_BIG_INT_UNSIGNED_NOT_NULL MAX_BIG_INT_UNSIGNED_AUTO_INCREMENT_NOT_NULL LONG_BLOB BLOB BLOB_NOT_NULL
var SqlTypeStrings__sinit int64 = 0
var SqlTypeStrings__sv_instance int64 = 0
func SqlTypeStrings__sget_instance() int64 {
	SqlTypeStrings__clinit()
	return SqlTypeStrings__sv_instance
	return 0
}
func SqlTypeStrings__sset_instance(v int64) int64 {
	SqlTypeStrings__clinit()
	SqlTypeStrings__sv_instance = v
	return v
	return 0
}
func SqlTypeStrings__clinit() int64 {
	if (SqlTypeStrings__sinit != 0) {
		return 0
	}
	SqlTypeStrings__sinit = 1
	Object__clinit()
	SqlTypeStrings__sv_instance = SqlTypeStrings__new_0()
	return 0
	return 0
}
func SqlTypeStrings__initFields(this int64) int64 {
	SqlTypeStrings__uset_CHAR_COLUMN(this, jr_literal(&jls_734341a8d450, "VARCHAR"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_INT_COLUMN(this, jr_literal(&jls_734341a8d450, "VARCHAR"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_SIZE(this, jr_literal(&jls_a165f05aa5b1, "(255)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_SIXTY_SIZE(this, jr_literal(&jls_8c80c8e14249, "(60)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_NOT_NULL(this, jr_literal(&jls_4feffbdfb117, "NOT NULL"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_ONE_SIZE(this, jr_literal(&jls_ca9b2bda1f27, "(1)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_TWO_SIZE(this, jr_literal(&jls_957e2083dcc1, "(2)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_THREE_SIZE(this, jr_literal(&jls_9b0a88915c69, "(3)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_SIX_SIZE(this, jr_literal(&jls_5ed2832b2703, "(6)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_ELEVEN_SIZE(this, jr_literal(&jls_cb446337e588, "(11)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_TWELVE_SIZE(this, jr_literal(&jls_f2a44f62c7ec, "(12)"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_ONE_KB_CHAR_COLUMN(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), jr_literal(&jls_448c43ffa3d2, "(1024)")), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_CHAR_COLUMN(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), SqlTypeStrings__uget_MAX_SIZE(this)), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_CHAR_COLUMN_NOT_NULL(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), SqlTypeStrings__uget_MAX_SIZE(this)), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_NOT_NULL(this)), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_SIXTY_CHAR_COLUMN_NOT_NULL(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), SqlTypeStrings__uget_SIXTY_SIZE(this)), SqlTypeStrings__uget_NOT_NULL(this)), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_ONE_CHAR_COLUMN_NOT_NULL(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), SqlTypeStrings__uget_ONE_SIZE(this)), SqlTypeStrings__uget_NOT_NULL(this)), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_SIX_CHAR_COLUMN_NOT_NULL(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), SqlTypeStrings__uget_SIX_SIZE(this)), SqlTypeStrings__uget_NOT_NULL(this)), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_TWELVE_CHAR_COLUMN_NOT_NULL(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), SqlTypeStrings__uget_CHAR_COLUMN(this)), SqlTypeStrings__uget_TWELVE_SIZE(this)), SqlTypeStrings__uget_NOT_NULL(this)), jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_TWO_INT_NOT_NULL(this, jr_literal(&jls_40e047928543, " INT(2) NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_THREE_INT_NOT_NULL(this, jr_literal(&jls_17878ee974fe, " INT(3) NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_FOUR_INT_NOT_NULL(this, jr_literal(&jls_e3cc9feb1f93, " INT(4) NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_INT_NOT_NULL(this, jr_literal(&jls_66b22cd64cb5, " INT(11) NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_INT_UNSIGNED(this, jr_literal(&jls_240b11becc38, " INT(11) UNSIGNED, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_INT_UNSIGNED_NOT_NULL(this, jr_literal(&jls_88d79918e9cb, " INT(11) UNSIGNED NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_BIG_INT_NOT_NULL(this, jr_literal(&jls_9d25483792f4, " BIGINT(19) NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_BIG_INT_UNSIGNED(this, jr_literal(&jls_9f58e28031dc, " BIGINT(19) UNSIGNED, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_BIG_INT_UNSIGNED_NOT_NULL(this, jr_literal(&jls_02f30392bfce, " BIGINT(19) UNSIGNED NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_MAX_BIG_INT_UNSIGNED_AUTO_INCREMENT_NOT_NULL(this, jr_literal(&jls_39e2e9db7106, " BIGINT(19) UNSIGNED AUTO_INCREMENT NOT NULL,"))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_LONG_BLOB(this, jr_literal(&jls_a9e41476e91f, " LONGBLOB, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_BLOB(this, jr_literal(&jls_06ac566ecf80, " BLOB, "))
	if (jexc != 0) {
		return 0
	}
	SqlTypeStrings__uset_BLOB_NOT_NULL(this, jr_literal(&jls_6c26360e85a6, " BLOB NOT NULL, "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SqlTypeStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return SqlTypeStrings__initFields(this)
	return 0
}
func SqlTypeStrings__new_0() int64 {
	SqlTypeStrings__clinit()
	var this int64 = jnew(jcid_SqlTypeStrings, jsize_SqlTypeStrings)
	_ = this
	SqlTypeStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SqlTypeStrings__s_getInstance_0() int64 {
	SqlTypeStrings__clinit()
	return SqlTypeStrings__sget_instance()
	return 0
	return 0
}
var jls_734341a8d450 int64 = 0
var jls_a165f05aa5b1 int64 = 0
var jls_8c80c8e14249 int64 = 0
var jls_4feffbdfb117 int64 = 0
var jls_ca9b2bda1f27 int64 = 0
var jls_957e2083dcc1 int64 = 0
var jls_9b0a88915c69 int64 = 0
var jls_5ed2832b2703 int64 = 0
var jls_cb446337e588 int64 = 0
var jls_f2a44f62c7ec int64 = 0
var jls_448c43ffa3d2 int64 = 0
var jls_40e047928543 int64 = 0
var jls_17878ee974fe int64 = 0
var jls_e3cc9feb1f93 int64 = 0
var jls_66b22cd64cb5 int64 = 0
var jls_240b11becc38 int64 = 0
var jls_88d79918e9cb int64 = 0
var jls_9d25483792f4 int64 = 0
var jls_9f58e28031dc int64 = 0
var jls_02f30392bfce int64 = 0
var jls_39e2e9db7106 int64 = 0
var jls_a9e41476e91f int64 = 0
var jls_06ac566ecf80 int64 = 0
var jls_6c26360e85a6 int64 = 0


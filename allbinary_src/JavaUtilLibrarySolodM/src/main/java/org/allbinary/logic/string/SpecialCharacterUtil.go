//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.string
// jclass SpecialCharacterUtil extends Object
var SpecialCharacterUtil__sinit int64 = 0
func SpecialCharacterUtil__clinit() int64 {
	if (SpecialCharacterUtil__sinit != 0) {
		return 0
	}
	SpecialCharacterUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func SpecialCharacterUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func SpecialCharacterUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return SpecialCharacterUtil__initFields(this)
	return 0
}
func SpecialCharacterUtil__new_0() int64 {
	SpecialCharacterUtil__clinit()
	var this int64 = jnew(jcid_SpecialCharacterUtil, jsize_SpecialCharacterUtil)
	_ = this
	SpecialCharacterUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SpecialCharacterUtil__s_getHashMap_0() int64 {
	SpecialCharacterUtil__clinit()
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	var l_commonPhoneStrings int64 = CommonPhoneStrings__s_getInstance_0()
	_ = l_commonPhoneStrings
	if (jexc != 0) {
		return 0
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_2ea220c617fe, "!"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_426bfa3d108c, "@"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_POUND(l_commonPhoneStrings), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_a705f61ec6c5, "$"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_3d5e1d9c067a, "%"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_c5e1d5938660, "^"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_AMPERSAND(l_commonSeps), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_STAR(l_commonPhoneStrings), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_PARENTHESIS_OPEN(l_commonSeps), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_PARENTHESIS_CLOSE(l_commonSeps), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_DASH(l_commonSeps), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_UNDERSCORE(l_commonSeps), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_PLUS(MathData__s_getInstance_0()), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_EQUALS(l_commonSeps), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_6ed588b9846e, "\\"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_6e4c7c8a2adc, "|"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_de2fce482459, ","), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_ac7326fd75cb, "<"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_536e5a433e1e, ">"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_949e7ddfebb3, "?"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_SEPARATOR(AbPathData__s_getInstance_0()), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_9c2e1e15531d, "~"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_1c2ada12532e, "`"), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
var jls_2ea220c617fe int64 = 0
var jls_426bfa3d108c int64 = 0
var jls_a705f61ec6c5 int64 = 0
var jls_3d5e1d9c067a int64 = 0
var jls_c5e1d5938660 int64 = 0
var jls_6ed588b9846e int64 = 0
var jls_6e4c7c8a2adc int64 = 0
var jls_de2fce482459 int64 = 0
var jls_ac7326fd75cb int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_949e7ddfebb3 int64 = 0
var jls_9c2e1e15531d int64 = 0
var jls_1c2ada12532e int64 = 0


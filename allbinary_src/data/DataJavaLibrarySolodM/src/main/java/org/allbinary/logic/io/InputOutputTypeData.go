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
// jpackage org.allbinary.logic.io
// jclass InputOutputTypeData extends Object
// jfield InputOutputTypeData NAME FILE RESPONSE DB JSP JSP_FRAGMENT PHP ASP PL DEFAULT DEFAULT_FRAGMENT
var InputOutputTypeData__sinit int64 = 0
var InputOutputTypeData__sv_instance int64 = 0
func InputOutputTypeData__sget_instance() int64 {
	InputOutputTypeData__clinit()
	return InputOutputTypeData__sv_instance
	return 0
}
func InputOutputTypeData__sset_instance(v int64) int64 {
	InputOutputTypeData__clinit()
	InputOutputTypeData__sv_instance = v
	return v
	return 0
}
func InputOutputTypeData__clinit() int64 {
	if (InputOutputTypeData__sinit != 0) {
		return 0
	}
	InputOutputTypeData__sinit = 1
	Object__clinit()
	InputOutputTypeData__sv_instance = InputOutputTypeData__new_0()
	return 0
	return 0
}
func InputOutputTypeData__initFields(this int64) int64 {
	InputOutputTypeData__uset_NAME(this, jr_literal(&jls_6621ead70417, "INPUT_OUTPUT_TYPE_NAME"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_FILE(this, jr_literal(&jls_0e5eb3fb25b4, "INPUT_OUTPUT_TYPE_FILE"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_RESPONSE(this, jr_literal(&jls_e0589fbeaf8b, "INPUT_OUTPUT_TYPE_RESPONSE"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_DB(this, jr_literal(&jls_4211d37c187c, "INPUT_OUTPUT_TYPE_DB"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_JSP(this, jr_literal(&jls_72ade8e32498, "jsp"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_JSP_FRAGMENT(this, jr_literal(&jls_afcd78fbda43, "jspf"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_PHP(this, jr_literal(&jls_20fb4a85e444, "php"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_ASP(this, jr_literal(&jls_79dfa6c4ade7, "asp"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_PL(this, jr_literal(&jls_b5d2be176359, "pl"))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_DEFAULT(this, InputOutputTypeData__uget_JSP(this))
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__uset_DEFAULT_FRAGMENT(this, InputOutputTypeData__uget_JSP_FRAGMENT(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputOutputTypeData__s_getInstance_0() int64 {
	InputOutputTypeData__clinit()
	return InputOutputTypeData__sget_instance()
	return 0
	return 0
}
func InputOutputTypeData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputOutputTypeData__initFields(this)
	return 0
	return 0
}
func InputOutputTypeData__new_0() int64 {
	InputOutputTypeData__clinit()
	var this int64 = jnew(jcid_InputOutputTypeData, jsize_InputOutputTypeData)
	_ = this
	InputOutputTypeData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_6621ead70417 int64 = 0
var jls_0e5eb3fb25b4 int64 = 0
var jls_e0589fbeaf8b int64 = 0
var jls_4211d37c187c int64 = 0
var jls_72ade8e32498 int64 = 0
var jls_afcd78fbda43 int64 = 0
var jls_20fb4a85e444 int64 = 0
var jls_79dfa6c4ade7 int64 = 0
var jls_b5d2be176359 int64 = 0


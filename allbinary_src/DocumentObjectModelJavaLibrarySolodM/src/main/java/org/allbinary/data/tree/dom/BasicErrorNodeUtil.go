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
// jpackage org.allbinary.data.tree.dom
// jclass BasicErrorNodeUtil extends Object
var BasicErrorNodeUtil__sinit int64 = 0
func BasicErrorNodeUtil__clinit() int64 {
	if (BasicErrorNodeUtil__sinit != 0) {
		return 0
	}
	BasicErrorNodeUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicErrorNodeUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicErrorNodeUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicErrorNodeUtil__initFields(this)
	return 0
	return 0
}
func BasicErrorNodeUtil__new_0() int64 {
	BasicErrorNodeUtil__clinit()
	var this int64 = jnew(jcid_BasicErrorNodeUtil, jsize_BasicErrorNodeUtil)
	_ = this
	BasicErrorNodeUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicErrorNodeUtil__s_get_2__pOS(p_document int64, p_errorText int64) int64 {
	BasicErrorNodeUtil__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_errorText int64 = p_errorText
	_ = l_errorText
	for {
		var l_node int64 = jm_createElement_1__hS(l_document, jgetf_NAME(ErrorData__s_getInstance_0()))
		_ = l_node
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_TEXT(ErrorData__s_getInstance_0()), l_errorText))
		if (jexc != 0) {
			break
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(Exception__new_1(jr_literal(&jls_0809481a8aa5, "Error Node Creation Failure")))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_0809481a8aa5 int64 = 0


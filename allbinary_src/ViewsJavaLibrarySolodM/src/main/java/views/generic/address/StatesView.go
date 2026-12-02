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
// jpackage views.generic.address
// jclass StatesView extends Object implements DomNodeInterface
// jfield StatesView logUtil commonStrings
var StatesView__sinit int64 = 0
func StatesView__clinit() int64 {
	if (StatesView__sinit != 0) {
		return 0
	}
	StatesView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StatesView__initFields(this int64) int64 {
	StatesView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StatesView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StatesView__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StatesView__initFields(this)
	return 0
	return 0
}
func StatesView__new_0() int64 {
	StatesView__clinit()
	var this int64 = jnew(jcid_StatesView, jsize_StatesView)
	_ = this
	StatesView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StatesView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_node int64 = jm_createElement_1__hS(l_document, StreetAddressData__sget_STATES())
		_ = l_node
		if (jexc != 0) {
			break
		}
		var l_statesFile int64 = jr_concat(jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_LINEDATAPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())), jr_literal(&jls_237d28f0222e, "states.txt"))
		_ = l_statesFile
		if (jexc != 0) {
			break
		}
		var l_lineReader int64 = LineReader__new_1(l_statesFile)
		_ = l_lineReader
		if (jexc != 0) {
			break
		}
		for jt(jm_hasNext_0(l_lineReader)) {
			var l_option int64 = jm_next_0(l_lineReader)
			_ = l_option
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, StreetAddressData__sget_STATE(), l_option))
			if (jexc != 0) {
				break
			}
		}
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StatesView__uget_logUtil(this), jgetf_FAILURE(StatesView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_237d28f0222e int64 = 0
var jls_8cdc0846775d int64 = 0


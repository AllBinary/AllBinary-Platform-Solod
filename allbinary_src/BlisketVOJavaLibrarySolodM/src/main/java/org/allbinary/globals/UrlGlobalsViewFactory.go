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
// jpackage org.allbinary.globals
// jclass UrlGlobalsViewFactory extends Object
var UrlGlobalsViewFactory__sinit int64 = 0
func UrlGlobalsViewFactory__clinit() int64 {
	if (UrlGlobalsViewFactory__sinit != 0) {
		return 0
	}
	UrlGlobalsViewFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UrlGlobalsViewFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func UrlGlobalsViewFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UrlGlobalsViewFactory__initFields(this)
	return 0
	return 0
}
func UrlGlobalsViewFactory__new_0() int64 {
	UrlGlobalsViewFactory__clinit()
	var this int64 = jnew(jcid_UrlGlobalsViewFactory, jsize_UrlGlobalsViewFactory)
	_ = this
	UrlGlobalsViewFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UrlGlobalsViewFactory__s_getInstance_0() int64 {
	UrlGlobalsViewFactory__clinit()
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		return UrlGlobalsView__new_0()
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_db6626335f14, "GlobalsViewFactory"), jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_db6626335f14 int64 = 0


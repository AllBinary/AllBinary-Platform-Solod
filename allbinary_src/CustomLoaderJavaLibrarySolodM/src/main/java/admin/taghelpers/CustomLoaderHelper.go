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
// jpackage admin.taghelpers
// jclass CustomLoaderHelper extends Object
// jfield CustomLoaderHelper logUtil commonStrings
var CustomLoaderHelper__sinit int64 = 0
func CustomLoaderHelper__clinit() int64 {
	if (CustomLoaderHelper__sinit != 0) {
		return 0
	}
	CustomLoaderHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CustomLoaderHelper__initFields(this int64) int64 {
	CustomLoaderHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CustomLoaderHelper__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomLoaderHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomLoaderHelper__initFields(this)
	return 0
	return 0
}
func CustomLoaderHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	CustomLoaderHelper__clinit()
	var this int64 = jnew(jcid_CustomLoaderHelper, jsize_CustomLoaderHelper)
	_ = this
	CustomLoaderHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomLoaderHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomLoaderHelper__initFields(this)
	return 0
	return 0
}
func CustomLoaderHelper__new_0() int64 {
	CustomLoaderHelper__clinit()
	var this int64 = jnew(jcid_CustomLoaderHelper, jsize_CustomLoaderHelper)
	_ = this
	CustomLoaderHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomLoaderHelper__m_getWebappPath_0(this int64) int64 {
	for {
		return URLGLOBALS__s_getWebappPath_0()
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomLoaderHelper__m_setWebappPath_1__pS(this int64, p_path int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	for {
		var l_urlGlobals int64 = AppUrlGlobals__new_0()
		_ = l_urlGlobals
		if (jexc != 0) {
			break
		}
		jm_setWebappPath_1__hS(l_urlGlobals, l_path)
		if (jexc != 0) {
			break
		}
		URLGLOBALS__s_init_1__hO(l_urlGlobals)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CustomLoaderHelper__uget_logUtil(this), jgetf_EXCEPTION(CustomLoaderHelper__uget_commonStrings(this)), this, jr_literal(&jls_a2b56a7ef0cb, "setWebappPath()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_a2b56a7ef0cb int64 = 0


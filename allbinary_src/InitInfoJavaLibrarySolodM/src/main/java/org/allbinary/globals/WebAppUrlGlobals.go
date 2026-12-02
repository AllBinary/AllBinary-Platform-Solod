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
// jclass WebAppUrlGlobals extends UrlGlobalsInterface
// jfield WebAppUrlGlobals path isWebappPathSet
var WebAppUrlGlobals__sinit int64 = 0
func WebAppUrlGlobals__clinit() int64 {
	if (WebAppUrlGlobals__sinit != 0) {
		return 0
	}
	WebAppUrlGlobals__sinit = 1
	UrlGlobalsInterface__clinit()
	return 0
	return 0
}
func WebAppUrlGlobals__initFields(this int64) int64 {
	WebAppUrlGlobals__uset_isWebappPathSet(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WebAppUrlGlobals__init_0(this int64) int64 {
	UrlGlobalsInterface__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return WebAppUrlGlobals__initFields(this)
	return 0
}
func WebAppUrlGlobals__new_0() int64 {
	WebAppUrlGlobals__clinit()
	var this int64 = jnew(jcid_WebAppUrlGlobals, jsize_WebAppUrlGlobals)
	_ = this
	WebAppUrlGlobals__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WebAppUrlGlobals__m_isTestingMode_0(this int64) int64 {
	return jm_isTesting_0(InitInfo__s_getInstance_0())
	return 0
	return 0
}
func WebAppUrlGlobals__m_getWebappPath_0(this int64) int64 {
	return WebAppUrlGlobals__uget_path(this)
	return 0
	return 0
}
func WebAppUrlGlobals__m_setWebappPath_1__pS(this int64, p_path int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	l_path = l_path
	WebAppUrlGlobals__uset_isWebappPathSet(this, 1)
	return 0
	return 0
}
func WebAppUrlGlobals__m_getTestHtmlPath_0(this int64) int64 {
	return jm_getTestHtmlPath_0(InitInfo__s_getInstance_0())
	return 0
	return 0
}
func WebAppUrlGlobals__m_getMainPath_0(this int64) int64 {
	var l_mainPath int64 = jm_getMainPath_0(InitInfo__s_getInstance_0())
	_ = l_mainPath
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_mainPath))) {
		return l_mainPath
	} else if jt(WebAppUrlGlobals__uget_isWebappPathSet(this)) {
		return jm_getWebappPath_0(this)
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_8b18de86bc92, "Webapp Path is not set")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_8b18de86bc92 int64 = 0


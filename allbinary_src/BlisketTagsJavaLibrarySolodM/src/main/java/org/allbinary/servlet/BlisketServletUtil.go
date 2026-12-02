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
// jpackage org.allbinary.servlet
// jclass BlisketServletUtil extends Object
var BlisketServletUtil__sinit int64 = 0
var BlisketServletUtil__sv_instance int64 = 0
func BlisketServletUtil__sget_instance() int64 {
	BlisketServletUtil__clinit()
	return BlisketServletUtil__sv_instance
	return 0
}
func BlisketServletUtil__sset_instance(v int64) int64 {
	BlisketServletUtil__clinit()
	BlisketServletUtil__sv_instance = v
	return v
	return 0
}
func BlisketServletUtil__clinit() int64 {
	if (BlisketServletUtil__sinit != 0) {
		return 0
	}
	BlisketServletUtil__sinit = 1
	Object__clinit()
	BlisketServletUtil__sv_instance = BlisketServletUtil__new_0()
	return 0
	return 0
}
func BlisketServletUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func BlisketServletUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return BlisketServletUtil__initFields(this)
	return 0
}
func BlisketServletUtil__new_0() int64 {
	BlisketServletUtil__clinit()
	var this int64 = jnew(jcid_BlisketServletUtil, jsize_BlisketServletUtil)
	_ = this
	BlisketServletUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BlisketServletUtil__s_getInstance_0() int64 {
	BlisketServletUtil__clinit()
	return BlisketServletUtil__sget_instance()
	return 0
	return 0
}
func BlisketServletUtil__m_init_1__pO(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_urlGlobals int64 = AppUrlGlobals__new_0()
	_ = l_urlGlobals
	if (jexc != 0) {
		return 0
	}
	jm_setWebappPath_1__hU(l_urlGlobals, jm_getRealPath_1__hS(jm_getServletContext_0(l_request), jgetf_SEPARATOR(AbPathData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	URLGLOBALS__s_init_1__hO(l_urlGlobals)
	if (jexc != 0) {
		return 0
	}
	WebappClassLoaderInfo__s_setLoader_1__hU(jm_getClassLoader_0(BlisketServletUtil__u_getClass_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}


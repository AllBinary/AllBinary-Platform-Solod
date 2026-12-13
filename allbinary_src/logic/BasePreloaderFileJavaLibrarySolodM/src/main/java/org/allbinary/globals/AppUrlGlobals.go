//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.globals

// jclass AppUrlGlobals extends UrlGlobalsInterface
// jfield AppUrlGlobals path
var AppUrlGlobals__sinit int64 = 0
var AppUrlGlobals__sv_NULL_APP_URL_GLOBALS int64 = 0
func AppUrlGlobals__sget_NULL_APP_URL_GLOBALS() int64 {
    AppUrlGlobals__clinit()
    return AppUrlGlobals__sv_NULL_APP_URL_GLOBALS
    return 0
}
func AppUrlGlobals__sset_NULL_APP_URL_GLOBALS(v int64) int64 {
    AppUrlGlobals__clinit()
    AppUrlGlobals__sv_NULL_APP_URL_GLOBALS = v
    return v
    return 0
}
func AppUrlGlobals__clinit() int64 {
    if (AppUrlGlobals__sinit != 0) {
        return 0
    }
    AppUrlGlobals__sinit = 1
    UrlGlobalsInterface__clinit()
    AppUrlGlobals__sv_NULL_APP_URL_GLOBALS = AppUrlGlobals__new_0()
    return 0
    return 0
}
func AppUrlGlobals__initFields(this int64) int64 {
    AppUrlGlobals__uset_path(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AppUrlGlobals__init_0(this int64) int64 {
    UrlGlobalsInterface__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AppUrlGlobals__initFields(this)
    return 0
}
func AppUrlGlobals__new_0() int64 {
    AppUrlGlobals__clinit()
    var this int64 = jnew(jcid_AppUrlGlobals, jsize_AppUrlGlobals)
    _ = this
    AppUrlGlobals__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AppUrlGlobals__m_isTestingMode_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func AppUrlGlobals__m_getWebappPath_0(this int64) int64 {
        return AppUrlGlobals__uget_path(this)
    return 0
    return 0
}
func AppUrlGlobals__m_setWebappPath_1__pS(this int64, p_path int64) int64 {
    var l_path int64 = p_path
    _ = l_path
        AppUrlGlobals__uset_path(this, l_path)
        if jt(jnot((jb(jt(jm_endsWith_1__hS(AppUrlGlobals__uget_path(this), jr_literal(&jls_6ed588b9846e, "\\"))) || jt(jm_endsWith_1__hS(AppUrlGlobals__uget_path(this), jr_literal(&jls_bc35ab27cca2, "/"))))))) {
            AppUrlGlobals__uset_path(this, jr_concat(AppUrlGlobals__uget_path(this), jr_literal(&jls_6ed588b9846e, "\\")))
        }
    return 0
    return 0
}
func AppUrlGlobals__m_getTestHtmlPath_0(this int64) int64 {
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func AppUrlGlobals__m_getMainPath_0(this int64) int64 {
        return AppUrlGlobals__uget_path(this)
    return 0
    return 0
}
var jls_6ed588b9846e int64 = 0
var jls_bc35ab27cca2 int64 = 0


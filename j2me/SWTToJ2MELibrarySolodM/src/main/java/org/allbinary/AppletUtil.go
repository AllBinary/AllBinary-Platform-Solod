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
// jpackage org.allbinary

// jclass AppletUtil extends Object
var AppletUtil__sinit int64 = 0
var AppletUtil__sv_applet int64 = 0
func AppletUtil__sget_applet() int64 {
    AppletUtil__clinit()
    return AppletUtil__sv_applet
    return 0
}
func AppletUtil__sset_applet(v int64) int64 {
    AppletUtil__clinit()
    AppletUtil__sv_applet = v
    return v
    return 0
}
func AppletUtil__clinit() int64 {
    if (AppletUtil__sinit != 0) {
        return 0
    }
    AppletUtil__sinit = 1
    Object__clinit()
    AppletUtil__sv_applet = 0
    return 0
    return 0
}
func AppletUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func AppletUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AppletUtil__initFields(this)
    return 0
    return 0
}
func AppletUtil__new_0() int64 {
    AppletUtil__clinit()
    var this int64 = jnew(jcid_AppletUtil, jsize_AppletUtil)
    _ = this
    AppletUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AppletUtil__s_setApplet_0() int64 {
    AppletUtil__clinit()
        AppletUtil__sset_applet(1)
    return 0
    return 0
}
func AppletUtil__s_isAppletLoader_1__pO(p_anyType int64) int64 {
    AppletUtil__clinit()
    var l_anyType int64 = p_anyType
    _ = l_anyType
        return AppletUtil__sget_applet()
    return 0
    return 0
}


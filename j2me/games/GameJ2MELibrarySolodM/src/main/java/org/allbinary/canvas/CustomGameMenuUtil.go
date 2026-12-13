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
// jpackage org.allbinary.canvas

// jclass CustomGameMenuUtil extends Object
var CustomGameMenuUtil__sinit int64 = 0
func CustomGameMenuUtil__clinit() int64 {
    if (CustomGameMenuUtil__sinit != 0) {
        return 0
    }
    CustomGameMenuUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CustomGameMenuUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func CustomGameMenuUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CustomGameMenuUtil__initFields(this)
    return 0
}
func CustomGameMenuUtil__new_0() int64 {
    CustomGameMenuUtil__clinit()
    var this int64 = jnew(jcid_CustomGameMenuUtil, jsize_CustomGameMenuUtil)
    _ = this
    CustomGameMenuUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomGameMenuUtil__s_add_1__pO(p_canvas int64) int64 {
    CustomGameMenuUtil__clinit()
    var l_canvas int64 = p_canvas
    _ = l_canvas
        var l_gameCommandsFactory int64 = GameCommandsFactory__s_getInstance_0()
        _ = l_gameCommandsFactory
        if (jexc != 0) {
    return 0
    }
        if jt(AppletUtil__s_isAppletLoader_1__hO__xMyCanvas(l_canvas)) {
        } else if jt(J2MEUtil__s_isHTML_0()) {
        } else {
            jm_addCommand_1__hU(l_canvas, jgetf_EXIT_COMMAND(l_gameCommandsFactory))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}


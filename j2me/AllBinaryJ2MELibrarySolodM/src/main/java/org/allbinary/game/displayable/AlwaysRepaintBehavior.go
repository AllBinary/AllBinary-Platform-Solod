// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.displayable

// jclass AlwaysRepaintBehavior extends RepaintBehavior
// jfield AlwaysRepaintBehavior NAME
var AlwaysRepaintBehavior__sinit int64 = 0
var AlwaysRepaintBehavior__sv_instanceC int64 = 0
func AlwaysRepaintBehavior__sget_instanceC() int64 {
    AlwaysRepaintBehavior__clinit()
    return AlwaysRepaintBehavior__sv_instanceC
    return 0
}
func AlwaysRepaintBehavior__sset_instanceC(v int64) int64 {
    AlwaysRepaintBehavior__clinit()
    AlwaysRepaintBehavior__sv_instanceC = v
    return v
    return 0
}
func AlwaysRepaintBehavior__clinit() int64 {
    if (AlwaysRepaintBehavior__sinit != 0) {
        return 0
    }
    AlwaysRepaintBehavior__sinit = 1
    RepaintBehavior__clinit()
    AlwaysRepaintBehavior__sv_instanceC = AlwaysRepaintBehavior__new_0()
    return 0
    return 0
}
func AlwaysRepaintBehavior__initFields(this int64) int64 {
    AlwaysRepaintBehavior__uset_NAME(this, jr_literal(&jls_fba65029e5bc, "AlwaysRepaintBehavior"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AlwaysRepaintBehavior__init_0(this int64) int64 {
    RepaintBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AlwaysRepaintBehavior__initFields(this)
    return 0
}
func AlwaysRepaintBehavior__new_0() int64 {
    AlwaysRepaintBehavior__clinit()
    var this int64 = jnew(jcid_AlwaysRepaintBehavior, jsize_AlwaysRepaintBehavior)
    _ = this
    AlwaysRepaintBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AlwaysRepaintBehavior__s_getInstance_0() int64 {
    AlwaysRepaintBehavior__clinit()
        return AlwaysRepaintBehavior__sget_instanceC()
    return 0
    return 0
}
func AlwaysRepaintBehavior__m_repaint_1__pO(this int64, p_canvas int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_openGLFeatureFactory int64 = OpenGLFeatureFactory__s_getInstance_0()
        _ = l_openGLFeatureFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(l_features, jgetf_OPENGL(l_openGLFeatureFactory))) {
            jm_process_0(DisplayInfoSingleton__s_getInstance_0())
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_thread int64 = Thread__new_2(RepaintRunnable__new_1(l_canvas), AlwaysRepaintBehavior__uget_NAME(this))
            _ = l_thread
            if (jexc != 0) {
    return 0
    }
            jm_start_0(l_thread)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AlwaysRepaintBehavior__m_onChangeRepaint_1__pO(this int64, p_canvas int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
    return 0
    return 0
}
var jls_fba65029e5bc int64 = 0


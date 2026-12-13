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

// jclass RepaintBehavior extends Object
// jfield RepaintBehavior logUtil NAME
var RepaintBehavior__sinit int64 = 0
var RepaintBehavior__sv_instance int64 = 0
func RepaintBehavior__sget_instance() int64 {
    RepaintBehavior__clinit()
    return RepaintBehavior__sv_instance
    return 0
}
func RepaintBehavior__sset_instance(v int64) int64 {
    RepaintBehavior__clinit()
    RepaintBehavior__sv_instance = v
    return v
    return 0
}
func RepaintBehavior__clinit() int64 {
    if (RepaintBehavior__sinit != 0) {
        return 0
    }
    RepaintBehavior__sinit = 1
    Object__clinit()
    RepaintBehavior__sv_instance = RepaintBehavior__new_0()
    return 0
    return 0
}
func RepaintBehavior__initFields(this int64) int64 {
    RepaintBehavior__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RepaintBehavior__uset_NAME(this, jr_literal(&jls_b0b4657ab7bc, "RepaintBehavior"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RepaintBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RepaintBehavior__initFields(this)
    return 0
}
func RepaintBehavior__new_0() int64 {
    RepaintBehavior__clinit()
    var this int64 = jnew(jcid_RepaintBehavior, jsize_RepaintBehavior)
    _ = this
    RepaintBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RepaintBehavior__s_getInstance_0() int64 {
    RepaintBehavior__clinit()
        return RepaintBehavior__sget_instance()
    return 0
    return 0
}
func RepaintBehavior__m_repaint_1__pO(this int64, p_canvas int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
    return 0
    return 0
}
func RepaintBehavior__m_onChangeRepaint_1__pO(this int64, p_canvas int64) int64 {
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
            var l_thread int64 = Thread__new_2(RepaintRunnable__new_1(l_canvas), RepaintBehavior__uget_NAME(this))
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
var jls_b0b4657ab7bc int64 = 0


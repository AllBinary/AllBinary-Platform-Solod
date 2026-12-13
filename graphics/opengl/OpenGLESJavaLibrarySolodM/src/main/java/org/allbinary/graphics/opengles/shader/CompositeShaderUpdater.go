// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.graphics.opengles.shader

// jclass CompositeShaderUpdater extends ShaderUpdater
// jfield CompositeShaderUpdater commonSeps shaderStrings uniformBlockHandleArray uniformBlockArray uniformHandleArray uniformArray attributeHandleArray attributeArray
var CompositeShaderUpdater__sinit int64 = 0
var CompositeShaderUpdater__sv_instanceC int64 = 0
func CompositeShaderUpdater__sget_instanceC() int64 {
    CompositeShaderUpdater__clinit()
    return CompositeShaderUpdater__sv_instanceC
    return 0
}
func CompositeShaderUpdater__sset_instanceC(v int64) int64 {
    CompositeShaderUpdater__clinit()
    CompositeShaderUpdater__sv_instanceC = v
    return v
    return 0
}
func CompositeShaderUpdater__clinit() int64 {
    if (CompositeShaderUpdater__sinit != 0) {
        return 0
    }
    CompositeShaderUpdater__sinit = 1
    ShaderUpdater__clinit()
    CompositeShaderUpdater__sv_instanceC = CompositeShaderUpdater__new_4(jm_getArrayInstance_0(StringUtil__s_getInstance_0()), jm_getArrayInstance_0(StringUtil__s_getInstance_0()), jm_getArrayInstance_0(StringUtil__s_getInstance_0()), jgetf_NULL_INT_ARRAY(NullUtil__s_getInstance_0()))
    return 0
    return 0
}
func CompositeShaderUpdater__initFields(this int64) int64 {
    CompositeShaderUpdater__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CompositeShaderUpdater__uset_shaderStrings(this, ShaderStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CompositeShaderUpdater__s_getInstance_0() int64 {
    CompositeShaderUpdater__clinit()
        return CompositeShaderUpdater__sget_instanceC()
    return 0
    return 0
}
func CompositeShaderUpdater__init_4(this int64, p_uniformBlockArray int64, p_uniformArray int64, p_attributeArray int64, p_attributeHandleArray int64) int64 {
    var l_uniformBlockArray int64 = p_uniformBlockArray
    _ = l_uniformBlockArray
    var l_uniformArray int64 = p_uniformArray
    _ = l_uniformArray
    var l_attributeArray int64 = p_attributeArray
    _ = l_attributeArray
    var l_attributeHandleArray int64 = p_attributeHandleArray
    _ = l_attributeHandleArray
    ShaderUpdater__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CompositeShaderUpdater__initFields(this)
        CompositeShaderUpdater__uset_uniformBlockArray(this, l_uniformBlockArray)
        CompositeShaderUpdater__uset_uniformBlockHandleArray(this, jr_newArray(jr_alen(CompositeShaderUpdater__uget_uniformBlockArray(this))))
        if (jexc != 0) {
    return 0
    }
        CompositeShaderUpdater__uset_uniformArray(this, l_uniformArray)
        CompositeShaderUpdater__uset_uniformHandleArray(this, jr_newArray(jr_alen(CompositeShaderUpdater__uget_uniformArray(this))))
        if (jexc != 0) {
    return 0
    }
        CompositeShaderUpdater__uset_attributeArray(this, l_attributeArray)
        CompositeShaderUpdater__uset_attributeHandleArray(this, l_attributeHandleArray)
    return 0
    return 0
}
func CompositeShaderUpdater__new_4(p_uniformBlockArray int64, p_uniformArray int64, p_attributeArray int64, p_attributeHandleArray int64) int64 {
    CompositeShaderUpdater__clinit()
    var this int64 = jnew(jcid_CompositeShaderUpdater, jsize_CompositeShaderUpdater)
    _ = this
    CompositeShaderUpdater__init_4(this, p_uniformBlockArray, p_uniformArray, p_attributeArray, p_attributeHandleArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CompositeShaderUpdater__m_onSurfaceCreated_3__pOOI(this int64, p_gl int64, p_eglConfig int64, p_programHandle int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_eglConfig int64 = p_eglConfig
    _ = l_eglConfig
    var l_programHandle int64 = p_programHandle
    _ = l_programHandle
    return 0
    return 0
}
func CompositeShaderUpdater__m_onSurfaceDestroyed_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    return 0
    return 0
}


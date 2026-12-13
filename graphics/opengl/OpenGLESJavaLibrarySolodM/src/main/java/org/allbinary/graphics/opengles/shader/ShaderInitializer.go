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

// jclass ShaderInitializer extends Object
// jfield ShaderInitializer commonStrings
var ShaderInitializer__sinit int64 = 0
var ShaderInitializer__sv_instance int64 = 0
func ShaderInitializer__sget_instance() int64 {
    ShaderInitializer__clinit()
    return ShaderInitializer__sv_instance
    return 0
}
func ShaderInitializer__sset_instance(v int64) int64 {
    ShaderInitializer__clinit()
    ShaderInitializer__sv_instance = v
    return v
    return 0
}
func ShaderInitializer__clinit() int64 {
    if (ShaderInitializer__sinit != 0) {
        return 0
    }
    ShaderInitializer__sinit = 1
    Object__clinit()
    ShaderInitializer__sv_instance = ShaderInitializer__new_0()
    return 0
    return 0
}
func ShaderInitializer__initFields(this int64) int64 {
    ShaderInitializer__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ShaderInitializer__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ShaderInitializer__initFields(this)
    return 0
}
func ShaderInitializer__new_0() int64 {
    ShaderInitializer__clinit()
    var this int64 = jnew(jcid_ShaderInitializer, jsize_ShaderInitializer)
    _ = this
    ShaderInitializer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ShaderInitializer__s_getInstance_0() int64 {
    ShaderInitializer__clinit()
        return ShaderInitializer__sget_instance()
    return 0
    return 0
}
func ShaderInitializer__m_init_3__pOAA(this int64, p_gl int64, p_shader int64, p_attributeArray int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_shader int64 = p_shader
    _ = l_shader
    var l_attributeArray int64 = p_attributeArray
    _ = l_attributeArray
        return (-1)
    return 0
    return 0
}


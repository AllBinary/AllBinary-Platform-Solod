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

// jclass SimpleShaderInitializer extends ShaderInitializer
var SimpleShaderInitializer__sinit int64 = 0
var SimpleShaderInitializer__sv_instanceC int64 = 0
func SimpleShaderInitializer__sget_instanceC() int64 {
    SimpleShaderInitializer__clinit()
    return SimpleShaderInitializer__sv_instanceC
    return 0
}
func SimpleShaderInitializer__sset_instanceC(v int64) int64 {
    SimpleShaderInitializer__clinit()
    SimpleShaderInitializer__sv_instanceC = v
    return v
    return 0
}
func SimpleShaderInitializer__clinit() int64 {
    if (SimpleShaderInitializer__sinit != 0) {
        return 0
    }
    SimpleShaderInitializer__sinit = 1
    ShaderInitializer__clinit()
    SimpleShaderInitializer__sv_instanceC = SimpleShaderInitializer__new_0()
    return 0
    return 0
}
func SimpleShaderInitializer__initFields(this int64) int64 {
    return 0
    return 0
}
func SimpleShaderInitializer__init_0(this int64) int64 {
    ShaderInitializer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SimpleShaderInitializer__initFields(this)
    return 0
}
func SimpleShaderInitializer__new_0() int64 {
    SimpleShaderInitializer__clinit()
    var this int64 = jnew(jcid_SimpleShaderInitializer, jsize_SimpleShaderInitializer)
    _ = this
    SimpleShaderInitializer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimpleShaderInitializer__s_getInstance_0() int64 {
    SimpleShaderInitializer__clinit()
        return SimpleShaderInitializer__sget_instanceC()
    return 0
    return 0
}


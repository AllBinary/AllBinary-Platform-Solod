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

// jclass LoadedShaderManager extends Object
var LoadedShaderManager__sinit int64 = 0
var LoadedShaderManager__sv_instance int64 = 0
func LoadedShaderManager__sget_instance() int64 {
    LoadedShaderManager__clinit()
    return LoadedShaderManager__sv_instance
    return 0
}
func LoadedShaderManager__sset_instance(v int64) int64 {
    LoadedShaderManager__clinit()
    LoadedShaderManager__sv_instance = v
    return v
    return 0
}
func LoadedShaderManager__clinit() int64 {
    if (LoadedShaderManager__sinit != 0) {
        return 0
    }
    LoadedShaderManager__sinit = 1
    Object__clinit()
    LoadedShaderManager__sv_instance = ShaderManager__new_2((-1), (-1))
    return 0
    return 0
}
func LoadedShaderManager__initFields(this int64) int64 {
    return 0
    return 0
}
func LoadedShaderManager__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LoadedShaderManager__initFields(this)
    return 0
}
func LoadedShaderManager__new_0() int64 {
    LoadedShaderManager__clinit()
    var this int64 = jnew(jcid_LoadedShaderManager, jsize_LoadedShaderManager)
    _ = this
    LoadedShaderManager__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LoadedShaderManager__s_getInstance_0() int64 {
    LoadedShaderManager__clinit()
        return LoadedShaderManager__sget_instance()
    return 0
    return 0
}


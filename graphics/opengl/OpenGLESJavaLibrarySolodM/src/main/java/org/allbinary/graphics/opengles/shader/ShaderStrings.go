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

// jclass ShaderStrings extends Object
// jfield ShaderStrings NO_PROGRAM_HANDLE UNIFORM_BLOCK_HANDLE UNIFORM_HANDLE UNIFORM_ATTRIBUTE_HANDLE
var ShaderStrings__sinit int64 = 0
var ShaderStrings__sv_instance int64 = 0
func ShaderStrings__sget_instance() int64 {
    ShaderStrings__clinit()
    return ShaderStrings__sv_instance
    return 0
}
func ShaderStrings__sset_instance(v int64) int64 {
    ShaderStrings__clinit()
    ShaderStrings__sv_instance = v
    return v
    return 0
}
func ShaderStrings__clinit() int64 {
    if (ShaderStrings__sinit != 0) {
        return 0
    }
    ShaderStrings__sinit = 1
    Object__clinit()
    ShaderStrings__sv_instance = ShaderStrings__new_0()
    return 0
    return 0
}
func ShaderStrings__initFields(this int64) int64 {
    ShaderStrings__uset_NO_PROGRAM_HANDLE(this, jr_literal(&jls_0958e3258d9b, "No program handle"))
    if (jexc != 0) {
        return 0
    }
    ShaderStrings__uset_UNIFORM_BLOCK_HANDLE(this, jr_literal(&jls_2f61169794d5, "Uniform Block Handle: "))
    if (jexc != 0) {
        return 0
    }
    ShaderStrings__uset_UNIFORM_HANDLE(this, jr_literal(&jls_35ef817f2e74, "Uniform Handle: "))
    if (jexc != 0) {
        return 0
    }
    ShaderStrings__uset_UNIFORM_ATTRIBUTE_HANDLE(this, jr_literal(&jls_f51429c60ae3, "Uniform Attribute Handle: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ShaderStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ShaderStrings__initFields(this)
    return 0
}
func ShaderStrings__new_0() int64 {
    ShaderStrings__clinit()
    var this int64 = jnew(jcid_ShaderStrings, jsize_ShaderStrings)
    _ = this
    ShaderStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ShaderStrings__s_getInstance_0() int64 {
    ShaderStrings__clinit()
        return ShaderStrings__sget_instance()
    return 0
    return 0
}
var jls_0958e3258d9b int64 = 0
var jls_2f61169794d5 int64 = 0
var jls_35ef817f2e74 int64 = 0
var jls_f51429c60ae3 int64 = 0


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

// jclass ModelViewProjection extends Object
var ModelViewProjection__sinit int64 = 0
var ModelViewProjection__sv_instance int64 = 0
func ModelViewProjection__sget_instance() int64 {
    ModelViewProjection__clinit()
    return ModelViewProjection__sv_instance
    return 0
}
func ModelViewProjection__sset_instance(v int64) int64 {
    ModelViewProjection__clinit()
    ModelViewProjection__sv_instance = v
    return v
    return 0
}
func ModelViewProjection__clinit() int64 {
    if (ModelViewProjection__sinit != 0) {
        return 0
    }
    ModelViewProjection__sinit = 1
    Object__clinit()
    ModelViewProjection__sv_instance = ModelViewProjection__new_0()
    return 0
    return 0
}
func ModelViewProjection__initFields(this int64) int64 {
    return 0
    return 0
}
func ModelViewProjection__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ModelViewProjection__initFields(this)
    return 0
}
func ModelViewProjection__new_0() int64 {
    ModelViewProjection__clinit()
    var this int64 = jnew(jcid_ModelViewProjection, jsize_ModelViewProjection)
    _ = this
    ModelViewProjection__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ModelViewProjection__s_getInstance_0() int64 {
    ModelViewProjection__clinit()
        return ModelViewProjection__sget_instance()
    return 0
    return 0
}
func ModelViewProjection__m_get_0(this int64) int64 {
        return jgetf_NULL_FLOAT_ARRAY(NullUtil__s_getInstance_0())
    return 0
    return 0
}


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
// jpackage org.allbinary.device

// jclass OpenGLESGraphicsCompositeFactory extends Object
// jfield OpenGLESGraphicsCompositeFactory openGLESGraphicsFactory
var OpenGLESGraphicsCompositeFactory__sinit int64 = 0
var OpenGLESGraphicsCompositeFactory__sv_instance int64 = 0
func OpenGLESGraphicsCompositeFactory__sget_instance() int64 {
    OpenGLESGraphicsCompositeFactory__clinit()
    return OpenGLESGraphicsCompositeFactory__sv_instance
    return 0
}
func OpenGLESGraphicsCompositeFactory__sset_instance(v int64) int64 {
    OpenGLESGraphicsCompositeFactory__clinit()
    OpenGLESGraphicsCompositeFactory__sv_instance = v
    return v
    return 0
}
func OpenGLESGraphicsCompositeFactory__clinit() int64 {
    if (OpenGLESGraphicsCompositeFactory__sinit != 0) {
        return 0
    }
    OpenGLESGraphicsCompositeFactory__sinit = 1
    Object__clinit()
    OpenGLESGraphicsCompositeFactory__sv_instance = OpenGLESGraphicsCompositeFactory__new_0()
    return 0
    return 0
}
func OpenGLESGraphicsCompositeFactory__initFields(this int64) int64 {
    OpenGLESGraphicsCompositeFactory__uset_openGLESGraphicsFactory(this, OpenGLESGraphicsFactory__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLESGraphicsCompositeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLESGraphicsCompositeFactory__initFields(this)
    return 0
}
func OpenGLESGraphicsCompositeFactory__new_0() int64 {
    OpenGLESGraphicsCompositeFactory__clinit()
    var this int64 = jnew(jcid_OpenGLESGraphicsCompositeFactory, jsize_OpenGLESGraphicsCompositeFactory)
    _ = this
    OpenGLESGraphicsCompositeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLESGraphicsCompositeFactory__s_getInstance_0() int64 {
    OpenGLESGraphicsCompositeFactory__clinit()
        return OpenGLESGraphicsCompositeFactory__sget_instance()
    return 0
    return 0
}
func OpenGLESGraphicsCompositeFactory__m_set_1__pO(this int64, p_openGLESGraphicsFactory int64) int64 {
    var l_openGLESGraphicsFactory int64 = p_openGLESGraphicsFactory
    _ = l_openGLESGraphicsFactory
        OpenGLESGraphicsCompositeFactory__uset_openGLESGraphicsFactory(this, l_openGLESGraphicsFactory)
    return 0
    return 0
}
func OpenGLESGraphicsCompositeFactory__m_get_0(this int64) int64 {
        return OpenGLESGraphicsCompositeFactory__uget_openGLESGraphicsFactory(this)
    return 0
    return 0
}


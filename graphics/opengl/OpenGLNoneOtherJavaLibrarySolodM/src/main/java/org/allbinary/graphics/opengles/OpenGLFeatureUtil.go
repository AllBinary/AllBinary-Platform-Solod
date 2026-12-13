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
// jpackage org.allbinary.graphics.opengles

// jclass OpenGLFeatureUtil extends Object
var OpenGLFeatureUtil__sinit int64 = 0
var OpenGLFeatureUtil__sv_instance int64 = 0
func OpenGLFeatureUtil__sget_instance() int64 {
    OpenGLFeatureUtil__clinit()
    return OpenGLFeatureUtil__sv_instance
    return 0
}
func OpenGLFeatureUtil__sset_instance(v int64) int64 {
    OpenGLFeatureUtil__clinit()
    OpenGLFeatureUtil__sv_instance = v
    return v
    return 0
}
func OpenGLFeatureUtil__clinit() int64 {
    if (OpenGLFeatureUtil__sinit != 0) {
        return 0
    }
    OpenGLFeatureUtil__sinit = 1
    Object__clinit()
    OpenGLFeatureUtil__sv_instance = OpenGLFeatureUtil__new_0()
    return 0
    return 0
}
func OpenGLFeatureUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLFeatureUtil__s_getInstance_0() int64 {
    OpenGLFeatureUtil__clinit()
        return OpenGLFeatureUtil__sget_instance()
    return 0
    return 0
}
func OpenGLFeatureUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureUtil__initFields(this)
    return 0
    return 0
}
func OpenGLFeatureUtil__new_0() int64 {
    OpenGLFeatureUtil__clinit()
    var this int64 = jnew(jcid_OpenGLFeatureUtil, jsize_OpenGLFeatureUtil)
    _ = this
    OpenGLFeatureUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLFeatureUtil__m_isAnyThreed_0(this int64) int64 {
        return 0
    return 0
    return 0
}


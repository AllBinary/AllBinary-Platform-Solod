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
// jpackage org.allbinary.audio

// jclass AudioContentTypeData extends Object
// jfield AudioContentTypeData name
var AudioContentTypeData__sinit int64 = 0
func AudioContentTypeData__clinit() int64 {
    if (AudioContentTypeData__sinit != 0) {
        return 0
    }
    AudioContentTypeData__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AudioContentTypeData__initFields(this int64) int64 {
    return 0
    return 0
}
func AudioContentTypeData__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeData__initFields(this)
        AudioContentTypeData__uset_name(this, l_name)
    return 0
    return 0
}
func AudioContentTypeData__new_1(p_name int64) int64 {
    AudioContentTypeData__clinit()
    var this int64 = jnew(jcid_AudioContentTypeData, jsize_AudioContentTypeData)
    _ = this
    AudioContentTypeData__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AudioContentTypeData__m_getName_0(this int64) int64 {
        return AudioContentTypeData__uget_name(this)
    return 0
    return 0
}


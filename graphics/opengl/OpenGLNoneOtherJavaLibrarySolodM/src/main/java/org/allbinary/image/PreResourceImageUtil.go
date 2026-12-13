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
// jpackage org.allbinary.image

// jclass PreResourceImageUtil extends Object
var PreResourceImageUtil__sinit int64 = 0
var PreResourceImageUtil__sv_instance int64 = 0
func PreResourceImageUtil__sget_instance() int64 {
    PreResourceImageUtil__clinit()
    return PreResourceImageUtil__sv_instance
    return 0
}
func PreResourceImageUtil__sset_instance(v int64) int64 {
    PreResourceImageUtil__clinit()
    PreResourceImageUtil__sv_instance = v
    return v
    return 0
}
func PreResourceImageUtil__clinit() int64 {
    if (PreResourceImageUtil__sinit != 0) {
        return 0
    }
    PreResourceImageUtil__sinit = 1
    Object__clinit()
    PreResourceImageUtil__sv_instance = PreResourceImageUtil__new_0()
    return 0
    return 0
}
func PreResourceImageUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func PreResourceImageUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PreResourceImageUtil__initFields(this)
    return 0
}
func PreResourceImageUtil__new_0() int64 {
    PreResourceImageUtil__clinit()
    var this int64 = jnew(jcid_PreResourceImageUtil, jsize_PreResourceImageUtil)
    _ = this
    PreResourceImageUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PreResourceImageUtil__s_getInstance_0() int64 {
    PreResourceImageUtil__clinit()
        return PreResourceImageUtil__sget_instance()
    return 0
    return 0
}
func PreResourceImageUtil__m_encapsulate_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
        return l_image
    return 0
    return 0
}
func PreResourceImageUtil__m_updateGL_2__pOO(this int64, p_gl int64, p_image int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_image int64 = p_image
    _ = l_image
    return 0
    return 0
}
func PreResourceImageUtil__m_update_2__pOO(this int64, p_graphics int64, p_image int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_image int64 = p_image
    _ = l_image
    return 0
    return 0
}


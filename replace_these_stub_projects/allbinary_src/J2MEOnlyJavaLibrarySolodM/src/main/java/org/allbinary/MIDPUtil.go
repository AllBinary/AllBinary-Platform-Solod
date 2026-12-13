//
// AllBinary Open License Version 1
// Copyright (c) 2026 AllBinary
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
// jpackage org.allbinary

// jclass MIDPUtil extends Object
var MIDPUtil__sinit int64 = 0
var MIDPUtil__sv_instance int64 = 0
func MIDPUtil__sget_instance() int64 {
    MIDPUtil__clinit()
    return MIDPUtil__sv_instance
    return 0
}
func MIDPUtil__sset_instance(v int64) int64 {
    MIDPUtil__clinit()
    MIDPUtil__sv_instance = v
    return v
    return 0
}
func MIDPUtil__clinit() int64 {
    if (MIDPUtil__sinit != 0) {
        return 0
    }
    MIDPUtil__sinit = 1
    Object__clinit()
    MIDPUtil__sv_instance = MIDPUtil__new_0()
    return 0
    return 0
}
func MIDPUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func MIDPUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MIDPUtil__initFields(this)
    return 0
}
func MIDPUtil__new_0() int64 {
    MIDPUtil__clinit()
    var this int64 = jnew(jcid_MIDPUtil, jsize_MIDPUtil)
    _ = this
    MIDPUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MIDPUtil__s_getInstance_0() int64 {
    MIDPUtil__clinit()
        return MIDPUtil__sget_instance()
    return 0
    return 0
}
func MIDPUtil__m_createImageWH_2__pII(this int64, p_width int64, p_height int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        return Image__s_createImageWH_2(l_width, l_height)
    return 0
    return 0
}
func MIDPUtil__m_createImageFromByteArray_3__pAII(this int64, p_imageData int64, p_imageOffset int64, p_imageLength int64) int64 {
    var l_imageData int64 = p_imageData
    _ = l_imageData
    var l_imageOffset int64 = p_imageOffset
    _ = l_imageOffset
    var l_imageLength int64 = p_imageLength
    _ = l_imageLength
        return Image__s_createImageFromByteArray_3(l_imageData, l_imageOffset, l_imageLength)
    return 0
    return 0
}
func MIDPUtil__m_createImageFromInputStream_1__pO(this int64, p_inputStream int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
        return Image__s_createImageFromInputStream_1(l_inputStream)
    return 0
    return 0
}
func MIDPUtil__m_createPlayerFromInputStream_2__pOS(this int64, p_inputStream int64, p_type int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
    var l_type int64 = p_type
    _ = l_type
        return Manager__s_createPlayerFromInputStream_2(l_inputStream, l_type)
    return 0
    return 0
}
func MIDPUtil__m_appendItem_2__pOO(this int64, p_form int64, p_item int64) int64 {
    var l_form int64 = p_form
    _ = l_form
    var l_item int64 = p_item
    _ = l_item
        return jm_appendItem_1(l_form, l_item)
    return 0
    return 0
}


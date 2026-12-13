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
// jpackage org.allbinary.vector

// jclass VectorInfo extends Object
// jfield VectorInfo width height points totalFrames
var VectorInfo__sinit int64 = 0
func VectorInfo__clinit() int64 {
    if (VectorInfo__sinit != 0) {
        return 0
    }
    VectorInfo__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func VectorInfo__initFields(this int64) int64 {
    return 0
    return 0
}
func VectorInfo__init_4(this int64, p_width int64, p_height int64, p_points int64, p_totalFrames int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_points int64 = p_points
    _ = l_points
    var l_totalFrames int64 = p_totalFrames
    _ = l_totalFrames
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VectorInfo__initFields(this)
        VectorInfo__uset_width(this, l_width)
        VectorInfo__uset_height(this, l_height)
        VectorInfo__uset_points(this, l_points)
        VectorInfo__uset_totalFrames(this, l_totalFrames)
    return 0
    return 0
}
func VectorInfo__new_4(p_width int64, p_height int64, p_points int64, p_totalFrames int64) int64 {
    VectorInfo__clinit()
    var this int64 = jnew(jcid_VectorInfo, jsize_VectorInfo)
    _ = this
    VectorInfo__init_4(this, p_width, p_height, p_points, p_totalFrames)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorInfo__m_getWidth_0(this int64) int64 {
        return VectorInfo__uget_width(this)
    return 0
    return 0
}
func VectorInfo__m_setWidth_1__pI(this int64, p_width int64) int64 {
    var l_width int64 = p_width
    _ = l_width
        VectorInfo__uset_width(this, l_width)
    return 0
    return 0
}
func VectorInfo__m_getHeight_0(this int64) int64 {
        return VectorInfo__uget_height(this)
    return 0
    return 0
}
func VectorInfo__m_setHeight_1__pI(this int64, p_height int64) int64 {
    var l_height int64 = p_height
    _ = l_height
        VectorInfo__uset_height(this, l_height)
    return 0
    return 0
}
func VectorInfo__m_getPoints_0(this int64) int64 {
        return VectorInfo__uget_points(this)
    return 0
    return 0
}
func VectorInfo__m_setPoints_1__pA(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
        VectorInfo__uset_points(this, l_points)
    return 0
    return 0
}
func VectorInfo__m_getTotalFrames_0(this int64) int64 {
        return VectorInfo__uget_totalFrames(this)
    return 0
    return 0
}
func VectorInfo__m_setTotalFrames_1__pI(this int64, p_totalFrames int64) int64 {
    var l_totalFrames int64 = p_totalFrames
    _ = l_totalFrames
        VectorInfo__uset_totalFrames(this, l_totalFrames)
    return 0
    return 0
}


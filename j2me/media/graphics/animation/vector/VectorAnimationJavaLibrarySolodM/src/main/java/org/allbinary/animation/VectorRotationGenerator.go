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
// jpackage org.allbinary.animation

// jclass VectorRotationGenerator extends Object
// jfield VectorRotationGenerator logUtil vectorAnimationUtil angleFactory
var VectorRotationGenerator__sinit int64 = 0
var VectorRotationGenerator__sv_instance int64 = 0
func VectorRotationGenerator__sget_instance() int64 {
    VectorRotationGenerator__clinit()
    return VectorRotationGenerator__sv_instance
    return 0
}
func VectorRotationGenerator__sset_instance(v int64) int64 {
    VectorRotationGenerator__clinit()
    VectorRotationGenerator__sv_instance = v
    return v
    return 0
}
func VectorRotationGenerator__clinit() int64 {
    if (VectorRotationGenerator__sinit != 0) {
        return 0
    }
    VectorRotationGenerator__sinit = 1
    Object__clinit()
    VectorRotationGenerator__sv_instance = VectorRotationGenerator__new_0()
    return 0
    return 0
}
func VectorRotationGenerator__initFields(this int64) int64 {
    VectorRotationGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    VectorRotationGenerator__uset_vectorAnimationUtil(this, VectorAnimationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    VectorRotationGenerator__uset_angleFactory(this, AngleFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func VectorRotationGenerator__s_getInstance_0() int64 {
    VectorRotationGenerator__clinit()
        return VectorRotationGenerator__sget_instance()
    return 0
    return 0
}
func VectorRotationGenerator__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VectorRotationGenerator__initFields(this)
    return 0
    return 0
}
func VectorRotationGenerator__new_0() int64 {
    VectorRotationGenerator__clinit()
    var this int64 = jnew(jcid_VectorRotationGenerator, jsize_VectorRotationGenerator)
    _ = this
    VectorRotationGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorRotationGenerator__m_getInstance_1__pO(this int64, p_vectorRotationInfo int64) int64 {
    var l_vectorRotationInfo int64 = p_vectorRotationInfo
    _ = l_vectorRotationInfo
        return jm_getInstanceFrames_4__hIIUI(this, jm_getWidth_0(l_vectorRotationInfo), jm_getHeight_0(l_vectorRotationInfo), jm_getPoints_0(l_vectorRotationInfo), jm_getTotalFrames_0(l_vectorRotationInfo))
    return 0
    return 0
}
func VectorRotationGenerator__m_getInstanceFrames_4__pIIAI(this int64, p_width int64, p_height int64, p_points int64, p_frames int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_points int64 = p_points
    _ = l_points
    var l_frames int64 = p_frames
    _ = l_frames
        for {
            var l_totalAngle int64 = jgetf_TOTAL_ANGLE(VectorRotationGenerator__uget_angleFactory(this))
            _ = l_totalAngle
            var l_angleIncrement int64 = jidiv(l_totalAngle, l_frames)
            _ = l_angleIncrement
            var l_pointsBasicArrayList int64 = BasicArrayListS__new_1(jidiv(l_totalAngle, l_angleIncrement))
            _ = l_pointsBasicArrayList
            if (jexc != 0) {
    break
    }
            var l_pointBasicArrayList int64 = BasicArrayListS__new_1(jr_alen(l_points))
            _ = l_pointBasicArrayList
            if (jexc != 0) {
    break
    }
            var l_pointFactory int64 = PointFactory__s_getInstance_0()
            _ = l_pointFactory
            if (jexc != 0) {
    break
    }
            var l_size int64 = jr_alen(l_points)
            _ = l_size
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N69311 bool = true
_ = jfirst_N69311
                for {
                    if (!jfirst_N69311) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N69311 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jm_add_1__hU(l_pointBasicArrayList, jm_createXY_2__hUU(l_pointFactory, jr_aget(jr_aget(l_points, l_index), 0), jr_aget(jr_aget(l_points, l_index), 1)))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            var l_index int64 = 0
            _ = l_index
            for jt(jb(l_index < l_totalAngle)) {
                jm_add_1__hO(l_pointsBasicArrayList, jm_getListAtAngle_4__hIIOU(this, l_width, l_height, l_pointBasicArrayList, jm_getAt_1__hI(VectorRotationGenerator__uget_angleFactory(this), l_index)))
                if (jexc != 0) {
    break
    }
                l_index = ji(l_index + l_angleIncrement)
            }
            if (jexc != 0) {
    break
    }
            var l_newPoints int64 = jm_toAnimationArrayFromListOfPointListWithPointsPerFrame_2__hOI__xBasicArrayList_int(VectorRotationGenerator__uget_vectorAnimationUtil(this), l_pointsBasicArrayList, jm_size_0(l_pointBasicArrayList))
            _ = l_newPoints
            if (jexc != 0) {
    break
    }
            return l_newPoints
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(VectorRotationGenerator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            return jgetf_NULL_INT_ARRAY_ARRAY_ARRAY(NullUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorRotationGenerator__m_getListAtAngle_4__pIIOO(this int64, p_width int64, p_height int64, p_pointBasicArrayList int64, p_angle int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_pointBasicArrayList int64 = p_pointBasicArrayList
    _ = l_pointBasicArrayList
    var l_angle int64 = p_angle
    _ = l_angle
        var l_graphicsPipe int64 = BasicGraphicsPipeline__new_1(l_pointBasicArrayList)
        _ = l_graphicsPipe
        if (jexc != 0) {
    return 0
    }
        jm_createMatrix_0(l_graphicsPipe)
        if (jexc != 0) {
    return 0
    }
        jm_translate_2__hII(l_graphicsPipe, ji(0 - (jishr(l_width, 1))), ji(0 - (jishr(l_height, 1))))
        if (jexc != 0) {
    return 0
    }
        jm_rotateToAngle_1__hO__xAngle(l_graphicsPipe, l_angle)
        if (jexc != 0) {
    return 0
    }
        jm_translate_2__hII(l_graphicsPipe, (jishr(l_width, 1)), (jishr(l_height, 1)))
        if (jexc != 0) {
    return 0
    }
        return jm_getMatrix_0(l_graphicsPipe)
    return 0
    return 0
}


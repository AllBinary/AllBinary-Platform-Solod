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

// jclass VectorMirrorGenerator extends Object
// jfield VectorMirrorGenerator logUtil vectorAnimationUtil
var VectorMirrorGenerator__sinit int64 = 0
var VectorMirrorGenerator__sv_instance int64 = 0
func VectorMirrorGenerator__sget_instance() int64 {
    VectorMirrorGenerator__clinit()
    return VectorMirrorGenerator__sv_instance
    return 0
}
func VectorMirrorGenerator__sset_instance(v int64) int64 {
    VectorMirrorGenerator__clinit()
    VectorMirrorGenerator__sv_instance = v
    return v
    return 0
}
func VectorMirrorGenerator__clinit() int64 {
    if (VectorMirrorGenerator__sinit != 0) {
        return 0
    }
    VectorMirrorGenerator__sinit = 1
    Object__clinit()
    VectorMirrorGenerator__sv_instance = VectorMirrorGenerator__new_0()
    return 0
    return 0
}
func VectorMirrorGenerator__initFields(this int64) int64 {
    VectorMirrorGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    VectorMirrorGenerator__uset_vectorAnimationUtil(this, VectorAnimationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func VectorMirrorGenerator__s_getInstance_0() int64 {
    VectorMirrorGenerator__clinit()
        return VectorMirrorGenerator__sget_instance()
    return 0
    return 0
}
func VectorMirrorGenerator__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VectorMirrorGenerator__initFields(this)
    return 0
    return 0
}
func VectorMirrorGenerator__new_0() int64 {
    VectorMirrorGenerator__clinit()
    var this int64 = jnew(jcid_VectorMirrorGenerator, jsize_VectorMirrorGenerator)
    _ = this
    VectorMirrorGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorMirrorGenerator__m_getInstance_2__pAI(this int64, p_points int64, p_width int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_width int64 = p_width
    _ = l_width
        for {
            var l_pointFactory int64 = PointFactory__s_getInstance_0()
            _ = l_pointFactory
            if (jexc != 0) {
    break
    }
            var l_pointBasicArrayList int64 = 0
            _ = l_pointBasicArrayList
            var l_nextPoints int64 = 0
            _ = l_nextPoints
            var l_size2 int64 = 0
            _ = l_size2
            var l_size int64 = jr_alen(l_points)
            _ = l_size
            var l_pointsBasicArrayList int64 = BasicArrayListS__new_1(l_size)
            _ = l_pointsBasicArrayList
            if (jexc != 0) {
    break
    }
            {
                var l_frame int64 = 0
            _ = l_frame
                var jfirst_N68710 bool = true
_ = jfirst_N68710
                for {
                    if (!jfirst_N68710) {
                        l_frame = ji(l_frame + 1)
                    }
                    jfirst_N68710 = false
                    if (!jt(jb(l_frame < l_size))) {
                        break
                    }
                l_nextPoints = jr_aget(l_points, l_frame)
                if (jexc != 0) {
    break
    }
                l_size2 = jr_alen(l_nextPoints)
                l_pointBasicArrayList = BasicArrayListS__new_1(l_size2)
                if (jexc != 0) {
    break
    }
                {
                    var l_index int64 = 0
                _ = l_index
                    var jfirst_N68828 bool = true
_ = jfirst_N68828
                    for {
                        if (!jfirst_N68828) {
                            l_index = ji(l_index + 1)
                        }
                        jfirst_N68828 = false
                        if (!jt(jb(l_index < l_size2))) {
                            break
                        }
                    jm_add_1__hU(l_pointBasicArrayList, jm_createXY_2__hUU(l_pointFactory, jr_aget(jr_aget(l_nextPoints, l_index), 0), jr_aget(jr_aget(l_nextPoints, l_index), 1)))
                    if (jexc != 0) {
    break
    }
                    }
                }
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xBasicArrayList(l_pointsBasicArrayList, l_pointBasicArrayList)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N69097 bool = true
_ = jfirst_N69097
                for {
                    if (!jfirst_N69097) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N69097 = false
                    if (!jt(jb(l_index < jr_alen(l_points)))) {
                        break
                    }
                jm_add_1__hU(l_pointsBasicArrayList, jm_getInstance_2__hOI__xBasicArrayList_int(this, jr_aget(jgetf_objectArray(l_pointsBasicArrayList), l_index), l_width))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            var l_newPoints int64 = jm_toAnimationArrayFromListOfPointList_1__hO__xBasicArrayList(VectorMirrorGenerator__uget_vectorAnimationUtil(this), l_pointsBasicArrayList)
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
            jm_put_4__hSOSU(VectorMirrorGenerator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
func VectorMirrorGenerator__m_getInstance_2__pOI(this int64, p_pointBasicArrayList int64, p_width int64) int64 {
    var l_pointBasicArrayList int64 = p_pointBasicArrayList
    _ = l_pointBasicArrayList
    var l_width int64 = p_width
    _ = l_width
        var l_graphicsPipe int64 = BasicGraphicsPipeline__new_1(l_pointBasicArrayList)
        _ = l_graphicsPipe
        if (jexc != 0) {
    return 0
    }
        jm_createMatrix_0(l_graphicsPipe)
        if (jexc != 0) {
    return 0
    }
        jm_mirror_1__hI(l_graphicsPipe, l_width)
        if (jexc != 0) {
    return 0
    }
        return jm_getMatrix_0(l_graphicsPipe)
    return 0
    return 0
}


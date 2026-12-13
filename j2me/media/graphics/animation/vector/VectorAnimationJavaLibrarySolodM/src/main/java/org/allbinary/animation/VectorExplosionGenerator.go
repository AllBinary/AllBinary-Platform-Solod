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

// jclass VectorExplosionGenerator extends Object
// jfield VectorExplosionGenerator RANDOM ROTATION vectorAnimationUtil randomRotationFactory
var VectorExplosionGenerator__sinit int64 = 0
var VectorExplosionGenerator__sv_instance int64 = 0
func VectorExplosionGenerator__sget_instance() int64 {
    VectorExplosionGenerator__clinit()
    return VectorExplosionGenerator__sv_instance
    return 0
}
func VectorExplosionGenerator__sset_instance(v int64) int64 {
    VectorExplosionGenerator__clinit()
    VectorExplosionGenerator__sv_instance = v
    return v
    return 0
}
func VectorExplosionGenerator__clinit() int64 {
    if (VectorExplosionGenerator__sinit != 0) {
        return 0
    }
    VectorExplosionGenerator__sinit = 1
    Object__clinit()
    VectorExplosionGenerator__sv_instance = VectorExplosionGenerator__new_0()
    return 0
    return 0
}
func VectorExplosionGenerator__initFields(this int64) int64 {
    VectorExplosionGenerator__uset_RANDOM(this, VectorExplosionType__new_0())
    if (jexc != 0) {
        return 0
    }
    VectorExplosionGenerator__uset_ROTATION(this, VectorExplosionType__new_0())
    if (jexc != 0) {
        return 0
    }
    VectorExplosionGenerator__uset_vectorAnimationUtil(this, VectorAnimationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    VectorExplosionGenerator__uset_randomRotationFactory(this, RandomRotationFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func VectorExplosionGenerator__s_getInstance_0() int64 {
    VectorExplosionGenerator__clinit()
        return VectorExplosionGenerator__sget_instance()
    return 0
    return 0
}
func VectorExplosionGenerator__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VectorExplosionGenerator__initFields(this)
    return 0
    return 0
}
func VectorExplosionGenerator__new_0() int64 {
    VectorExplosionGenerator__clinit()
    var this int64 = jnew(jcid_VectorExplosionGenerator, jsize_VectorExplosionGenerator)
    _ = this
    VectorExplosionGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorExplosionGenerator__m_createList_3__pOIO(this int64, p_list int64, p_howMuch int64, p_type int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_howMuch int64 = p_howMuch
    _ = l_howMuch
    var l_type int64 = p_type
    _ = l_type
        var l_point int64 = 0
        _ = l_point
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_points int64 = jr_newArray2(l_size, 2)
        _ = l_points
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67412 bool = true
_ = jfirst_N67412
            for {
                if (!jfirst_N67412) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67412 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_point = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jr_aset(jr_aget(l_points, l_index), 0, jm_getX_0(l_point))
            if (jexc != 0) {
    break
    }
            jr_aset(jr_aget(l_points, l_index), 1, jm_getY_0(l_point))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_createListFromPoints_4__hOAIO(this, l_list, l_points, l_howMuch, l_type)
    return 0
    return 0
}
func VectorExplosionGenerator__m_getInstance_3__pAIO(this int64, p_points int64, p_howMuch int64, p_type int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_howMuch int64 = p_howMuch
    _ = l_howMuch
    var l_type int64 = p_type
    _ = l_type
        var l_pointsBasicArrayList int64 = jm_getInstanceStartFrame_4__hAIOZ(this, l_points, l_howMuch, l_type, 1)
        _ = l_pointsBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_tempBasicArrayList int64 = jr_aget(jgetf_objectArray(l_pointsBasicArrayList), 0)
        _ = l_tempBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_newPoints int64 = jm_toAnimationArrayFromListOfPointListWithPointsPerFrame_2__hOI__xBasicArrayList_int(VectorExplosionGenerator__uget_vectorAnimationUtil(this), l_pointsBasicArrayList, jm_size_0(l_tempBasicArrayList))
        _ = l_newPoints
        if (jexc != 0) {
    return 0
    }
        return l_newPoints
    return 0
    return 0
}
func VectorExplosionGenerator__m_getInstanceStartFrame_4__pAIOZ(this int64, p_points int64, p_howMuch int64, p_type int64, p_startFrame int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_howMuch int64 = p_howMuch
    _ = l_howMuch
    var l_type int64 = p_type
    _ = l_type
    var l_startFrame int64 = p_startFrame
    _ = l_startFrame
        for {
            var l_pointsBasicArrayList int64 = BasicArrayListS__new_1(l_howMuch)
            _ = l_pointsBasicArrayList
            if (jexc != 0) {
    break
    }
            jm_add_1__hO(l_pointsBasicArrayList, jm_createPointsBasicArrayList_1__hA(this, l_points))
            if (jexc != 0) {
    break
    }
            var l_frameIndex int64 = 0
            _ = l_frameIndex
            var l_tempBasicArrayList int64 = 0
            _ = l_tempBasicArrayList
            var l_pointBasicArrayList int64 = 0
            _ = l_pointBasicArrayList
            for jt(jb(l_frameIndex < l_howMuch)) {
                l_tempBasicArrayList = jr_aget(jgetf_objectArray(l_pointsBasicArrayList), l_frameIndex)
                if (jexc != 0) {
    break
    }
                l_pointBasicArrayList = jm_createListFromPoints_4__hOAIO(this, l_tempBasicArrayList, l_points, l_howMuch, l_type)
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xBasicArrayList(l_pointsBasicArrayList, l_pointBasicArrayList)
                if (jexc != 0) {
    break
    }
                l_frameIndex = ji(l_frameIndex + 1)
            }
            if (jexc != 0) {
    break
    }
            if jt(jnot(l_startFrame)) {
                jm_removeAt_1__hI(l_pointsBasicArrayList, 0)
                if (jexc != 0) {
    break
    }
            }
            return l_pointsBasicArrayList
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jthrow(l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorExplosionGenerator__m_createListFromPoints_4__pOAIO(this int64, p_tempBasicArrayList int64, p_points int64, p_howMuch int64, p_type int64) int64 {
    var l_tempBasicArrayList int64 = p_tempBasicArrayList
    _ = l_tempBasicArrayList
    var l_points int64 = p_points
    _ = l_points
    var l_howMuch int64 = p_howMuch
    _ = l_howMuch
    var l_type int64 = p_type
    _ = l_type
        var l_index int64 = 0
        _ = l_index
        var l_pointBasicArrayList int64 = BasicArrayListD__new_0()
        _ = l_pointBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_sectionBasicArrayList int64 = 0
        _ = l_sectionBasicArrayList
        for jt(jb(l_index < jr_alen(l_points))) {
            l_sectionBasicArrayList = BasicArrayListD__new_0()
            if (jexc != 0) {
    break
    }
            for jt(jb(jr_aget(jr_aget(l_points, l_index), 0) != 1000)) {
                jm_add_1__hU(l_sectionBasicArrayList, jr_aget(jgetf_objectArray(l_tempBasicArrayList), l_index))
                if (jexc != 0) {
    break
    }
                l_index = ji(l_index + 1)
                if jt(jb(l_index >= jr_alen(l_points))) {
                    break
                }
            }
            if (jexc != 0) {
    break
    }
            l_sectionBasicArrayList = RandomTranslation__s_getInstance_2__hOI__xBasicArrayList_int(l_sectionBasicArrayList, l_howMuch)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_type == VectorExplosionGenerator__uget_ROTATION(this))) {
                l_sectionBasicArrayList = jm_getInstanceList_2__hOI__xBasicArrayList_int(VectorExplosionGenerator__uget_randomRotationFactory(this), l_sectionBasicArrayList, l_howMuch)
                if (jexc != 0) {
    break
    }
            }
            var l_size int64 = jm_size_0(l_sectionBasicArrayList)
            _ = l_size
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N69374 bool = true
_ = jfirst_N69374
                for {
                    if (!jfirst_N69374) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N69374 = false
                    if (!jt(jb(l_index2 < l_size))) {
                        break
                    }
                jm_add_1__hU(l_pointBasicArrayList, jr_aget(jgetf_objectArray(l_sectionBasicArrayList), l_index2))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            if jt(jb(l_index >= jr_alen(l_points))) {
                break
            } else if jt(jb(jr_aget(jr_aget(l_points, l_index), 0) == 1000)) {
                jm_add_1__hU(l_pointBasicArrayList, jr_aget(jgetf_objectArray(l_tempBasicArrayList), l_index))
                if (jexc != 0) {
    break
    }
                l_index = ji(l_index + 1)
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_pointBasicArrayList
    return 0
    return 0
}
func VectorExplosionGenerator__m_createPointsBasicArrayList_1__pA(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
        if jt(jb(jr_alen(l_points) == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_faa43e0023e6, "Not Points Provided")))
            if (jexc != 0) {
    return 0
    }
        }
        var l_firstPointBasicArrayList int64 = BasicArrayListS__new_1(jr_alen(l_points))
        _ = l_firstPointBasicArrayList
        if (jexc != 0) {
    return 0
    }
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70022 bool = true
_ = jfirst_N70022
            for {
                if (!jfirst_N70022) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70022 = false
                if (!jt(jb(l_index < jr_alen(l_points)))) {
                    break
                }
            jm_add_1__hU(l_firstPointBasicArrayList, jm_createXY_2__hUU(l_pointFactory, jr_aget(jr_aget(l_points, l_index), 0), jr_aget(jr_aget(l_points, l_index), 1)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_firstPointBasicArrayList
    return 0
    return 0
}
var jls_faa43e0023e6 int64 = 0


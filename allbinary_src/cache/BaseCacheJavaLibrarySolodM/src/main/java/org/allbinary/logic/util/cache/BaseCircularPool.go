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
// jpackage org.allbinary.logic.util.cache

// jclass BaseCircularPool extends Object
// jfield BaseCircularPool circularIndexUtil OBJECT_ARRAY
var BaseCircularPool__sinit int64 = 0
func BaseCircularPool__clinit() int64 {
    if (BaseCircularPool__sinit != 0) {
        return 0
    }
    BaseCircularPool__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BaseCircularPool__initFields(this int64) int64 {
    BaseCircularPool__uset_circularIndexUtil(this, CircularIndexUtil__sget_NULL_CIRCULAR_INDEX_UTIL())
    if (jexc != 0) {
        return 0
    }
    BaseCircularPool__uset_OBJECT_ARRAY(this, jgetf_NULL_OBJECT_ARRAY(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BaseCircularPool__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BaseCircularPool__initFields(this)
    return 0
}
func BaseCircularPool__new_0() int64 {
    BaseCircularPool__clinit()
    var this int64 = jnew(jcid_BaseCircularPool, jsize_BaseCircularPool)
    _ = this
    BaseCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseCircularPool__m_getNextInstance_0(this int64) int64 {
        var l_anyType int64 = jr_aget(BaseCircularPool__uget_OBJECT_ARRAY(this), jm_getIndex_0(BaseCircularPool__uget_circularIndexUtil(this)))
        _ = l_anyType
        if (jexc != 0) {
    return 0
    }
        jm_next_0(BaseCircularPool__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
        return l_anyType
    return 0
    return 0
}
func BaseCircularPool__m_init_1__pO(this int64, p_allBinaryObjectFactoryInterface int64) int64 {
    var l_allBinaryObjectFactoryInterface int64 = p_allBinaryObjectFactoryInterface
    _ = l_allBinaryObjectFactoryInterface
        jm_setIndex_1__hI(BaseCircularPool__uget_circularIndexUtil(this), 0)
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_getSize_0(BaseCircularPool__uget_circularIndexUtil(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66710 bool = true
_ = jfirst_N66710
            for {
                if (!jfirst_N66710) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66710 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(BaseCircularPool__uget_OBJECT_ARRAY(this), l_index, jm_getInstance_0(l_allBinaryObjectFactoryInterface))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseCircularPool__m_getInstance_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        return jr_aget(BaseCircularPool__uget_OBJECT_ARRAY(this), l_index)
    return 0
    return 0
}


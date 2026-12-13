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
// jpackage org.allbinary.logic.util.event

// jclass AllBinaryEventCircularPool extends BaseCircularPool
var AllBinaryEventCircularPool__sinit int64 = 0
func AllBinaryEventCircularPool__clinit() int64 {
    if (AllBinaryEventCircularPool__sinit != 0) {
        return 0
    }
    AllBinaryEventCircularPool__sinit = 1
    BaseCircularPool__clinit()
    return 0
    return 0
}
func AllBinaryEventCircularPool__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryEventCircularPool__init_1(this int64, p_max int64) int64 {
    var l_max int64 = p_max
    _ = l_max
    BaseCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryEventCircularPool__initFields(this)
        AllBinaryEventCircularPool__uset_OBJECT_ARRAY(this, jr_newArray(l_max))
        if (jexc != 0) {
    return 0
    }
        AllBinaryEventCircularPool__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(l_max))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryEventCircularPool__new_1(p_max int64) int64 {
    AllBinaryEventCircularPool__clinit()
    var this int64 = jnew(jcid_AllBinaryEventCircularPool, jsize_AllBinaryEventCircularPool)
    _ = this
    AllBinaryEventCircularPool__init_1(this, p_max)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryEventCircularPool__m_initAllBinaryEventCircularPool_1__pO(this int64, p_allBinaryEventObjectFactoryInterface int64) int64 {
    var l_allBinaryEventObjectFactoryInterface int64 = p_allBinaryEventObjectFactoryInterface
    _ = l_allBinaryEventObjectFactoryInterface
        jm_setIndex_1__hI(AllBinaryEventCircularPool__uget_circularIndexUtil(this), 0)
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_getSize_0(AllBinaryEventCircularPool__uget_circularIndexUtil(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66453 bool = true
_ = jfirst_N66453
            for {
                if (!jfirst_N66453) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66453 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(AllBinaryEventCircularPool__uget_OBJECT_ARRAY(this), l_index, jm_getInstance_0(l_allBinaryEventObjectFactoryInterface))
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


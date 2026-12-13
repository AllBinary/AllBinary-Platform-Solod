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
// jpackage org.allbinary.layer

// jclass AllBinaryLayerCircularPool extends BaseCircularPool
var AllBinaryLayerCircularPool__sinit int64 = 0
func AllBinaryLayerCircularPool__clinit() int64 {
    if (AllBinaryLayerCircularPool__sinit != 0) {
        return 0
    }
    AllBinaryLayerCircularPool__sinit = 1
    BaseCircularPool__clinit()
    return 0
    return 0
}
func AllBinaryLayerCircularPool__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryLayerCircularPool__init_0(this int64) int64 {
    BaseCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryLayerCircularPool__initFields(this)
    return 0
    return 0
}
func AllBinaryLayerCircularPool__new_0() int64 {
    AllBinaryLayerCircularPool__clinit()
    var this int64 = jnew(jcid_AllBinaryLayerCircularPool, jsize_AllBinaryLayerCircularPool)
    _ = this
    AllBinaryLayerCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryLayerCircularPool__m_initAllBinaryLayerCircularPool_2__pOI(this int64, p_allbinaryLayerFactoryInterface int64, p_total int64) int64 {
    var l_allbinaryLayerFactoryInterface int64 = p_allbinaryLayerFactoryInterface
    _ = l_allbinaryLayerFactoryInterface
    var l_total int64 = p_total
    _ = l_total
        AllBinaryLayerCircularPool__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(l_total))
        if (jexc != 0) {
    return 0
    }
        AllBinaryLayerCircularPool__uset_OBJECT_ARRAY(this, jr_newArray(l_total))
        if (jexc != 0) {
    return 0
    }
        {
            var l_localIndex int64 = 0
        _ = l_localIndex
            var jfirst_N66933 bool = true
_ = jfirst_N66933
            for {
                if (!jfirst_N66933) {
                    l_localIndex = ji(l_localIndex + 1)
                }
                jfirst_N66933 = false
                if (!jt(jb(l_localIndex < l_total))) {
                    break
                }
            jr_aset(AllBinaryLayerCircularPool__uget_OBJECT_ARRAY(this), l_localIndex, jm_getInstance_0(l_allbinaryLayerFactoryInterface))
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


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
// jpackage org.allbinary.graphics

// jclass GPointCircularPool extends BaseCircularPool
var GPointCircularPool__sinit int64 = 0
func GPointCircularPool__clinit() int64 {
    if (GPointCircularPool__sinit != 0) {
        return 0
    }
    GPointCircularPool__sinit = 1
    BaseCircularPool__clinit()
    return 0
    return 0
}
func GPointCircularPool__initFields(this int64) int64 {
    return 0
    return 0
}
func GPointCircularPool__init_1(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
    BaseCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GPointCircularPool__initFields(this)
        GPointCircularPool__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(l_size))
        if (jexc != 0) {
    return 0
    }
        GPointCircularPool__uset_OBJECT_ARRAY(this, jr_newArray(l_size))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N66444 bool = true
_ = jfirst_N66444
            for {
                if (!jfirst_N66444) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N66444 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(GPointCircularPool__uget_OBJECT_ARRAY(this), l_index, CustomGPoint__s_getInstance3_2__hII(0, 0))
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
func GPointCircularPool__new_1(p_size int64) int64 {
    GPointCircularPool__clinit()
    var this int64 = jnew(jcid_GPointCircularPool, jsize_GPointCircularPool)
    _ = this
    GPointCircularPool__init_1(this, p_size)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}


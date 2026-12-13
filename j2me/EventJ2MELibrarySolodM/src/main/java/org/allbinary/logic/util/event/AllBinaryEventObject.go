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

// jclass AllBinaryEventObject extends Object
// jfield AllBinaryEventObject source
var AllBinaryEventObject__sinit int64 = 0
var AllBinaryEventObject__sv_NULL_EVENT int64 = 0
func AllBinaryEventObject__sget_NULL_EVENT() int64 {
    AllBinaryEventObject__clinit()
    return AllBinaryEventObject__sv_NULL_EVENT
    return 0
}
func AllBinaryEventObject__sset_NULL_EVENT(v int64) int64 {
    AllBinaryEventObject__clinit()
    AllBinaryEventObject__sv_NULL_EVENT = v
    return v
    return 0
}
func AllBinaryEventObject__clinit() int64 {
    if (AllBinaryEventObject__sinit != 0) {
        return 0
    }
    AllBinaryEventObject__sinit = 1
    Object__clinit()
    AllBinaryEventObject__sv_NULL_EVENT = AllBinaryEventObject__new_1(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    return 0
    return 0
}
func AllBinaryEventObject__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryEventObject__init_1(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AllBinaryEventObject__initFields(this)
        AllBinaryEventObject__uset_source(this, l_anyType)
    return 0
    return 0
}
func AllBinaryEventObject__new_1(p_anyType int64) int64 {
    AllBinaryEventObject__clinit()
    var this int64 = jnew(jcid_AllBinaryEventObject, jsize_AllBinaryEventObject)
    _ = this
    AllBinaryEventObject__init_1(this, p_anyType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryEventObject__m_getSource_0(this int64) int64 {
        return AllBinaryEventObject__uget_source(this)
    return 0
    return 0
}
func AllBinaryEventObject__m_setSource_1__pO(this int64, p_source int64) int64 {
    var l_source int64 = p_source
    _ = l_source
        AllBinaryEventObject__uset_source(this, l_source)
    return 0
    return 0
}


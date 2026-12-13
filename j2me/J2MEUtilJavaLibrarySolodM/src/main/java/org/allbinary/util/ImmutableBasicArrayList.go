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
// jpackage org.allbinary.util

// jclass ImmutableBasicArrayList extends BasicArrayListS
// jfield ImmutableBasicArrayList name
var ImmutableBasicArrayList__sinit int64 = 0
func ImmutableBasicArrayList__clinit() int64 {
    if (ImmutableBasicArrayList__sinit != 0) {
        return 0
    }
    ImmutableBasicArrayList__sinit = 1
    BasicArrayListS__clinit()
    return 0
    return 0
}
func ImmutableBasicArrayList__initFields(this int64) int64 {
    return 0
    return 0
}
func ImmutableBasicArrayList__init_2(this int64, p_name int64, p_size int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_size int64 = p_size
    _ = l_size
        BasicArrayListS__init_1(this, l_size)
        if (jexc != 0) {
    return 0
    }
        ImmutableBasicArrayList__initFields(this)
        ImmutableBasicArrayList__uset_name(this, l_name)
    return 0
    return 0
}
func ImmutableBasicArrayList__new_2(p_name int64, p_size int64) int64 {
    ImmutableBasicArrayList__clinit()
    var this int64 = jnew(jcid_ImmutableBasicArrayList, jsize_ImmutableBasicArrayList)
    _ = this
    ImmutableBasicArrayList__init_2(this, p_name, p_size)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImmutableBasicArrayList__m_add_1__pO(this int64, p_e int64) int64 {
    var l_e int64 = p_e
    _ = l_e
        ForcedLogUtil__s_log_2__hSO(ImmutableBasicArrayList__uget_name(this), this)
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func ImmutableBasicArrayList__m_addAt_2__pIO(this int64, p_index int64, p_element int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_element int64 = p_element
    _ = l_element
        ForcedLogUtil__s_log_2__hSO(ImmutableBasicArrayList__uget_name(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImmutableBasicArrayList__m_toString_0(this int64) int64 {
        return ImmutableBasicArrayList__uget_name(this)
    return 0
    return 0
}


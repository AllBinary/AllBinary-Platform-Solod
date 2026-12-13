// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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

// jclass BasicArrayListS extends BasicArrayList
var BasicArrayListS__sinit int64 = 0
func BasicArrayListS__clinit() int64 {
    if (BasicArrayListS__sinit != 0) {
        return 0
    }
    BasicArrayListS__sinit = 1
    BasicArrayList__clinit()
    return 0
    return 0
}
func BasicArrayListS__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicArrayListS__init_1(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        BasicArrayList__init_1(this, jgetf_NULL_OBJECT_ARRAY(NullUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        BasicArrayListS__initFields(this)
        if jt(jb(l_size < 0)) {
            jthrow(IllegalArgumentException__new_1(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_83c11b62a093, "Init Size Exception: ")), l_size))))
            if (jexc != 0) {
    return 0
    }
        }
        BasicArrayListS__uset_objectArray(this, jr_newArray(l_size))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicArrayListS__new_1(p_size int64) int64 {
    BasicArrayListS__clinit()
    var this int64 = jnew(jcid_BasicArrayListS, jsize_BasicArrayListS)
    _ = this
    BasicArrayListS__init_1(this, p_size)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_83c11b62a093 int64 = 0


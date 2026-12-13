// 
// AllBinary Open License Version 1 
// Copyright (c) 2026 AllBinary 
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

// jclass ABHashSet extends HashSet
var ABHashSet__sinit int64 = 0
func ABHashSet__clinit() int64 {
    if (ABHashSet__sinit != 0) {
        return 0
    }
    ABHashSet__sinit = 1
    HashSet__clinit()
    return 0
    return 0
}
func ABHashSet__initFields(this int64) int64 {
    return 0
    return 0
}
func ABHashSet__init_0(this int64) int64 {
    HashSet__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ABHashSet__initFields(this)
    return 0
}
func ABHashSet__new_0() int64 {
    ABHashSet__clinit()
    var this int64 = jnew(jcid_ABHashSet, jsize_ABHashSet)
    _ = this
    ABHashSet__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}


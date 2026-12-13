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
// jpackage org.allbinary.logic.io

// jclass AbDataInputStream extends DataInputStream
var AbDataInputStream__sinit int64 = 0
func AbDataInputStream__clinit() int64 {
    if (AbDataInputStream__sinit != 0) {
        return 0
    }
    AbDataInputStream__sinit = 1
    DataInputStream__clinit()
    return 0
    return 0
}
func AbDataInputStream__initFields(this int64) int64 {
    return 0
    return 0
}
func AbDataInputStream__init_1(this int64, p_out int64) int64 {
    var l_out int64 = p_out
    _ = l_out
        DataInputStream__init_1(this, l_out)
        if (jexc != 0) {
    return 0
    }
        AbDataInputStream__initFields(this)
    return 0
    return 0
}
func AbDataInputStream__new_1(p_out int64) int64 {
    AbDataInputStream__clinit()
    var this int64 = jnew(jcid_AbDataInputStream, jsize_AbDataInputStream)
    _ = this
    AbDataInputStream__init_1(this, p_out)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}


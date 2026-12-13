// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass SWTUtil extends Object
var SWTUtil__sinit int64 = 0
var SWTUtil__sv_isSWT int64 = 0
func SWTUtil__sget_isSWT() int64 {
    SWTUtil__clinit()
    return SWTUtil__sv_isSWT
    return 0
}
func SWTUtil__sset_isSWT(v int64) int64 {
    SWTUtil__clinit()
    SWTUtil__sv_isSWT = v
    return v
    return 0
}
var SWTUtil__sv_SWT int64 = 0
func SWTUtil__sget_SWT() int64 {
    SWTUtil__clinit()
    return SWTUtil__sv_SWT
    return 0
}
func SWTUtil__sset_SWT(v int64) int64 {
    SWTUtil__clinit()
    SWTUtil__sv_SWT = v
    return v
    return 0
}
func SWTUtil__clinit() int64 {
    if (SWTUtil__sinit != 0) {
        return 0
    }
    SWTUtil__sinit = 1
    Object__clinit()
    SWTUtil__sv_isSWT = 1
    SWTUtil__sv_SWT = jr_literal(&jls_7cad2c0e7dea, "SWT")
    return 0
    return 0
}
func SWTUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func SWTUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SWTUtil__initFields(this)
    return 0
}
func SWTUtil__new_0() int64 {
    SWTUtil__clinit()
    var this int64 = jnew(jcid_SWTUtil, jsize_SWTUtil)
    _ = this
    SWTUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_7cad2c0e7dea int64 = 0


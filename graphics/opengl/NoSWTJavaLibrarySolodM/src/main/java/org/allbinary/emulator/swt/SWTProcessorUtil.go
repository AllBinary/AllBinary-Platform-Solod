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
// jpackage org.allbinary.emulator.swt

// jclass SWTProcessorUtil extends Object
// jfield SWTProcessorUtil swtProcessor
var SWTProcessorUtil__sinit int64 = 0
var SWTProcessorUtil__sv_instance int64 = 0
func SWTProcessorUtil__sget_instance() int64 {
    SWTProcessorUtil__clinit()
    return SWTProcessorUtil__sv_instance
    return 0
}
func SWTProcessorUtil__sset_instance(v int64) int64 {
    SWTProcessorUtil__clinit()
    SWTProcessorUtil__sv_instance = v
    return v
    return 0
}
func SWTProcessorUtil__clinit() int64 {
    if (SWTProcessorUtil__sinit != 0) {
        return 0
    }
    SWTProcessorUtil__sinit = 1
    Object__clinit()
    SWTProcessorUtil__sv_instance = SWTProcessorUtil__new_0()
    return 0
    return 0
}
func SWTProcessorUtil__initFields(this int64) int64 {
    SWTProcessorUtil__uset_swtProcessor(this, SWTProcessor__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SWTProcessorUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SWTProcessorUtil__initFields(this)
    return 0
}
func SWTProcessorUtil__new_0() int64 {
    SWTProcessorUtil__clinit()
    var this int64 = jnew(jcid_SWTProcessorUtil, jsize_SWTProcessorUtil)
    _ = this
    SWTProcessorUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SWTProcessorUtil__s_getInstance_0() int64 {
    SWTProcessorUtil__clinit()
        return SWTProcessorUtil__sget_instance()
    return 0
    return 0
}


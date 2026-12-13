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
// jpackage org.allbinary.logic.communication.log.config.type

// jclass LogConfigTypes extends Object
var LogConfigTypes__sinit int64 = 0
var LogConfigTypes__sv_LOGGING int64 = 0
func LogConfigTypes__sget_LOGGING() int64 {
    LogConfigTypes__clinit()
    return LogConfigTypes__sv_LOGGING
    return 0
}
func LogConfigTypes__sset_LOGGING(v int64) int64 {
    LogConfigTypes__clinit()
    LogConfigTypes__sv_LOGGING = v
    return v
    return 0
}
func LogConfigTypes__clinit() int64 {
    if (LogConfigTypes__sinit != 0) {
        return 0
    }
    LogConfigTypes__sinit = 1
    Object__clinit()
    LogConfigTypes__sv_LOGGING = BasicArrayListD__new_0()
    return 0
    return 0
}
func LogConfigTypes__initFields(this int64) int64 {
    return 0
    return 0
}
func LogConfigTypes__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LogConfigTypes__initFields(this)
    return 0
    return 0
}
func LogConfigTypes__new_0() int64 {
    LogConfigTypes__clinit()
    var this int64 = jnew(jcid_LogConfigTypes, jsize_LogConfigTypes)
    _ = this
    LogConfigTypes__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}


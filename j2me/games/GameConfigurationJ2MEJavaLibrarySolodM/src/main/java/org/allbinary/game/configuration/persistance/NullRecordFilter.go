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
// jpackage org.allbinary.game.configuration.persistance

// jclass NullRecordFilter extends Object implements RecordFilter
var NullRecordFilter__sinit int64 = 0
var NullRecordFilter__sv_NULL_RECORD_FILTER int64 = 0
func NullRecordFilter__sget_NULL_RECORD_FILTER() int64 {
    NullRecordFilter__clinit()
    return NullRecordFilter__sv_NULL_RECORD_FILTER
    return 0
}
func NullRecordFilter__sset_NULL_RECORD_FILTER(v int64) int64 {
    NullRecordFilter__clinit()
    NullRecordFilter__sv_NULL_RECORD_FILTER = v
    return v
    return 0
}
func NullRecordFilter__clinit() int64 {
    if (NullRecordFilter__sinit != 0) {
        return 0
    }
    NullRecordFilter__sinit = 1
    Object__clinit()
    NullRecordFilter__sv_NULL_RECORD_FILTER = NullRecordFilter__new_0()
    return 0
    return 0
}
func NullRecordFilter__initFields(this int64) int64 {
    return 0
    return 0
}
func NullRecordFilter__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullRecordFilter__initFields(this)
    return 0
}
func NullRecordFilter__new_0() int64 {
    NullRecordFilter__clinit()
    var this int64 = jnew(jcid_NullRecordFilter, jsize_NullRecordFilter)
    _ = this
    NullRecordFilter__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullRecordFilter__m_matches_1__pA(this int64, p_candidate int64) int64 {
    var l_candidate int64 = p_candidate
    _ = l_candidate
        return 1
    return 0
    return 0
}


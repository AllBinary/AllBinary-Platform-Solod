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
// jpackage org.allbinary.media.graphics.geography.map.racetrack

// jclass RaceTracksPathPrinter extends Object
var RaceTracksPathPrinter__sinit int64 = 0
func RaceTracksPathPrinter__clinit() int64 {
    if (RaceTracksPathPrinter__sinit != 0) {
        return 0
    }
    RaceTracksPathPrinter__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RaceTracksPathPrinter__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTracksPathPrinter__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RaceTracksPathPrinter__initFields(this)
    return 0
}
func RaceTracksPathPrinter__new_0() int64 {
    RaceTracksPathPrinter__clinit()
    var this int64 = jnew(jcid_RaceTracksPathPrinter, jsize_RaceTracksPathPrinter)
    _ = this
    RaceTracksPathPrinter__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTracksPathPrinter__m_printPath_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67053 bool = true
_ = jfirst_N67053
            for {
                if (!jfirst_N67053) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67053 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_anyType int64 = jm_get_1__hI(l_list, l_index)
            _ = l_anyType
            if (jexc != 0) {
    break
    }
            PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_e85be27b523a, "pathList.add(cellPositionFactory.getInstance")), jm_toString_0(l_anyType)), jr_literal(&jls_cff8f25b50f7, ");"))), this, jr_literal(&jls_c3978ec315ae, "printPath"))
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
func RaceTracksPathPrinter__m_printPaths_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67383 bool = true
_ = jfirst_N67383
            for {
                if (!jfirst_N67383) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67383 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_println(jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_5fde8e2555d2, " Path ")), l_index), jgetf_COLON_SEP(CommonLabels__s_getInstance_0()))))
            if (jexc != 0) {
    break
    }
            jm_printPath_1__hO__xBasicArrayList(this, jm_get_1__hI(l_list, l_index))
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
var jls_e85be27b523a int64 = 0
var jls_cff8f25b50f7 int64 = 0
var jls_c3978ec315ae int64 = 0
var jls_5fde8e2555d2 int64 = 0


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
// jpackage org.allbinary.logic.communication.http

// jclass HttpData extends Object
// jfield HttpData EQUALS PARAM_SEP URL_PARAM_SEP URL_LABEL
var HttpData__sinit int64 = 0
var HttpData__sv_instance int64 = 0
func HttpData__sget_instance() int64 {
    HttpData__clinit()
    return HttpData__sv_instance
    return 0
}
func HttpData__sset_instance(v int64) int64 {
    HttpData__clinit()
    HttpData__sv_instance = v
    return v
    return 0
}
func HttpData__clinit() int64 {
    if (HttpData__sinit != 0) {
        return 0
    }
    HttpData__sinit = 1
    Object__clinit()
    HttpData__sv_instance = HttpData__new_0()
    return 0
    return 0
}
func HttpData__initFields(this int64) int64 {
    HttpData__uset_URL_LABEL(this, jr_literal(&jls_2a26f12cec88, "Url: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HttpData__s_getInstance_0() int64 {
    HttpData__clinit()
        return HttpData__sget_instance()
    return 0
    return 0
}
func HttpData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HttpData__initFields(this)
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        HttpData__uset_EQUALS(this, jgetf_EQUALS(l_commonSeps))
        HttpData__uset_PARAM_SEP(this, jgetf_AMPERSAND(l_commonSeps))
        HttpData__uset_URL_PARAM_SEP(this, jgetf_QUESTION(l_commonSeps))
    return 0
    return 0
}
func HttpData__new_0() int64 {
    HttpData__clinit()
    var this int64 = jnew(jcid_HttpData, jsize_HttpData)
    _ = this
    HttpData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_2a26f12cec88 int64 = 0


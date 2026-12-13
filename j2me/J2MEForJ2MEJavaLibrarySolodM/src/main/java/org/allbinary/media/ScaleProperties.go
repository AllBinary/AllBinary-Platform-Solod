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
// jpackage org.allbinary.media

// jclass ScaleProperties extends Object
// jfield ScaleProperties scaleX scaleY scaleWidth scaleHeight shouldScale
var ScaleProperties__sinit int64 = 0
var ScaleProperties__sv_instance int64 = 0
func ScaleProperties__sget_instance() int64 {
    ScaleProperties__clinit()
    return ScaleProperties__sv_instance
    return 0
}
func ScaleProperties__sset_instance(v int64) int64 {
    ScaleProperties__clinit()
    ScaleProperties__sv_instance = v
    return v
    return 0
}
func ScaleProperties__clinit() int64 {
    if (ScaleProperties__sinit != 0) {
        return 0
    }
    ScaleProperties__sinit = 1
    Object__clinit()
    ScaleProperties__sv_instance = ScaleProperties__new_0()
    return 0
    return 0
}
func ScaleProperties__initFields(this int64) int64 {
    ScaleProperties__uset_scaleX(this, jd(1.0))
    if (jexc != 0) {
        return 0
    }
    ScaleProperties__uset_scaleY(this, jd(1.0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ScaleProperties__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ScaleProperties__initFields(this)
    return 0
}
func ScaleProperties__new_0() int64 {
    ScaleProperties__clinit()
    var this int64 = jnew(jcid_ScaleProperties, jsize_ScaleProperties)
    _ = this
    ScaleProperties__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScaleProperties__m_toString_0(this int64) int64 {
        return jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendfloat_1__hD(jm_append_1__hS(jm_appendfloat_1__hD(jm_append_1__hS(jm_appendboolean_1__hZ(jm_append_1__hS(StringMaker__new_0(), jgetf_COLON_SEP(CommonLabels__s_getInstance_0())), ScaleProperties__uget_shouldScale(this)), jr_literal(&jls_d499c17fa608, "scaleX: ")), ScaleProperties__uget_scaleX(this)), jr_literal(&jls_9d1d7b2e303a, "scaleY: ")), ScaleProperties__uget_scaleY(this)), jr_literal(&jls_6d48b72deb06, "scaleWidth: ")), ScaleProperties__uget_scaleWidth(this)), jr_literal(&jls_186bc4ea0204, "scaleHeight: ")), ScaleProperties__uget_scaleHeight(this)))
    return 0
    return 0
}
var jls_d499c17fa608 int64 = 0
var jls_9d1d7b2e303a int64 = 0
var jls_6d48b72deb06 int64 = 0
var jls_186bc4ea0204 int64 = 0


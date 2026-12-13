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
// jpackage org.allbinary.logic.math

// jclass J2SEMath extends Object
var J2SEMath__sinit int64 = 0
var J2SEMath__sv_instance int64 = 0
func J2SEMath__sget_instance() int64 {
    J2SEMath__clinit()
    return J2SEMath__sv_instance
    return 0
}
func J2SEMath__sset_instance(v int64) int64 {
    J2SEMath__clinit()
    J2SEMath__sv_instance = v
    return v
    return 0
}
func J2SEMath__clinit() int64 {
    if (J2SEMath__sinit != 0) {
        return 0
    }
    J2SEMath__sinit = 1
    Object__clinit()
    J2SEMath__sv_instance = J2SEMath__new_0()
    return 0
    return 0
}
func J2SEMath__initFields(this int64) int64 {
    return 0
    return 0
}
func J2SEMath__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return J2SEMath__initFields(this)
    return 0
}
func J2SEMath__new_0() int64 {
    J2SEMath__clinit()
    var this int64 = jnew(jcid_J2SEMath, jsize_J2SEMath)
    _ = this
    J2SEMath__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func J2SEMath__s_getInstance_0() int64 {
    J2SEMath__clinit()
        return J2SEMath__sget_instance()
    return 0
    return 0
}
func J2SEMath__m_round_1__pD(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        return Math__s_roundFloat_1(l_value)
    return 0
    return 0
}
func J2SEMath__m_abs_1__pD(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        var jif_N65955 int64 = 0
    if jt((jb(jf(l_value) < jf(jd(0.0))))) {
    jif_N65955 = jd(0.0 - jf(l_value))
    } else {
    jif_N65955 = l_value
    }
    return jif_N65955
    return 0
    return 0
}
func J2SEMath__m_absdouble_1__pD(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        var jif_N66047 int64 = 0
    if jt((jb(jf(l_value) < jf(jd(0.0))))) {
    jif_N66047 = jd(0.0 - jf(l_value))
    } else {
    jif_N66047 = l_value
    }
    return jif_N66047
    return 0
    return 0
}


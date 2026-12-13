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
// jpackage org.allbinary.game.displayable.canvas

// jclass CanvasUtil extends Object
var CanvasUtil__sinit int64 = 0
func CanvasUtil__clinit() int64 {
    if (CanvasUtil__sinit != 0) {
        return 0
    }
    CanvasUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CanvasUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func CanvasUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CanvasUtil__initFields(this)
    return 0
    return 0
}
func CanvasUtil__new_0() int64 {
    CanvasUtil__clinit()
    var this int64 = jnew(jcid_CanvasUtil, jsize_CanvasUtil)
    _ = this
    CanvasUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CanvasUtil__s_getKeyName_1__pI(p_key int64) int64 {
    CanvasUtil__clinit()
    var l_key int64 = p_key
    _ = l_key
        var l_commonPhoneStrings int64 = CommonPhoneStrings__s_getInstance_0()
        _ = l_commonPhoneStrings
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_key == Canvas__sget_UP())) {
            return jgetf_UP(l_commonPhoneStrings)
        } else if jt(jb(l_key == Canvas__sget_DOWN())) {
            return jgetf_DOWN(l_commonPhoneStrings)
        } else if jt(jb(l_key == Canvas__sget_RIGHT())) {
            return jgetf_RIGHT(l_commonPhoneStrings)
        } else if jt(jb(l_key == Canvas__sget_LEFT())) {
            return jgetf_LEFT(l_commonPhoneStrings)
        } else if jt(jb(l_key == Canvas__sget_FIRE())) {
            return jgetf_FIRE(l_commonPhoneStrings)
        }
        return jr_literal(&jls_e9d7ae593169, "UNKNOWN KEY")
    return 0
    return 0
}
var jls_e9d7ae593169 int64 = 0


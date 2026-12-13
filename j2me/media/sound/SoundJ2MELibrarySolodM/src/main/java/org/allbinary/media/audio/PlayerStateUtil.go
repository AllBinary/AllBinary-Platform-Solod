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
// jpackage org.allbinary.media.audio

// jclass PlayerStateUtil extends Object
// jfield PlayerStateUtil commonStrings UNREALIZED REALIZED PREFETCHED STARTED CLOSED
var PlayerStateUtil__sinit int64 = 0
var PlayerStateUtil__sv_instance int64 = 0
func PlayerStateUtil__sget_instance() int64 {
    PlayerStateUtil__clinit()
    return PlayerStateUtil__sv_instance
    return 0
}
func PlayerStateUtil__sset_instance(v int64) int64 {
    PlayerStateUtil__clinit()
    PlayerStateUtil__sv_instance = v
    return v
    return 0
}
func PlayerStateUtil__clinit() int64 {
    if (PlayerStateUtil__sinit != 0) {
        return 0
    }
    PlayerStateUtil__sinit = 1
    Object__clinit()
    PlayerStateUtil__sv_instance = PlayerStateUtil__new_0()
    return 0
    return 0
}
func PlayerStateUtil__initFields(this int64) int64 {
    PlayerStateUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PlayerStateUtil__uset_UNREALIZED(this, jr_literal(&jls_edb40049af61, "UNREALIZED"))
    if (jexc != 0) {
        return 0
    }
    PlayerStateUtil__uset_REALIZED(this, jr_literal(&jls_df2a6bfb46b0, "REALIZED"))
    if (jexc != 0) {
        return 0
    }
    PlayerStateUtil__uset_PREFETCHED(this, jr_literal(&jls_19408eef2dc7, "PREFETCHED"))
    if (jexc != 0) {
        return 0
    }
    PlayerStateUtil__uset_STARTED(this, jr_literal(&jls_f59d3d3d5802, "STARTED"))
    if (jexc != 0) {
        return 0
    }
    PlayerStateUtil__uset_CLOSED(this, jr_literal(&jls_5f63955d1373, "CLOSED"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlayerStateUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PlayerStateUtil__initFields(this)
    return 0
}
func PlayerStateUtil__new_0() int64 {
    PlayerStateUtil__clinit()
    var this int64 = jnew(jcid_PlayerStateUtil, jsize_PlayerStateUtil)
    _ = this
    PlayerStateUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlayerStateUtil__s_getInstance_0() int64 {
    PlayerStateUtil__clinit()
        return PlayerStateUtil__sget_instance()
    return 0
    return 0
}
func PlayerStateUtil__m_convert_1__pI(this int64, p_state int64) int64 {
    var l_state int64 = p_state
    _ = l_state
        if jt(jb(l_state == Player__sget_UNREALIZED())) {
            return PlayerStateUtil__uget_UNREALIZED(this)
        } else if jt(jb(l_state == Player__sget_REALIZED())) {
            return PlayerStateUtil__uget_REALIZED(this)
        } else if jt(jb(l_state == Player__sget_PREFETCHED())) {
            return PlayerStateUtil__uget_PREFETCHED(this)
        } else if jt(jb(l_state == Player__sget_STARTED())) {
            return PlayerStateUtil__uget_STARTED(this)
        } else if jt(jb(l_state == Player__sget_CLOSED())) {
            return PlayerStateUtil__uget_CLOSED(this)
        }
        return jgetf_UNKNOWN(PlayerStateUtil__uget_commonStrings(this))
    return 0
    return 0
}
var jls_edb40049af61 int64 = 0
var jls_df2a6bfb46b0 int64 = 0
var jls_19408eef2dc7 int64 = 0
var jls_f59d3d3d5802 int64 = 0
var jls_5f63955d1373 int64 = 0


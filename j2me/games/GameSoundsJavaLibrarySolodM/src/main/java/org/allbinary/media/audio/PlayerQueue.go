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
// jpackage org.allbinary.media.audio

// jclass PlayerQueue extends Object
// jfield PlayerQueue commonStrings list max
var PlayerQueue__sinit int64 = 0
var PlayerQueue__sv_TOTAL int64 = 0
func PlayerQueue__sget_TOTAL() int64 {
    PlayerQueue__clinit()
    return PlayerQueue__sv_TOTAL
    return 0
}
func PlayerQueue__sset_TOTAL(v int64) int64 {
    PlayerQueue__clinit()
    PlayerQueue__sv_TOTAL = v
    return v
    return 0
}
func PlayerQueue__clinit() int64 {
    if (PlayerQueue__sinit != 0) {
        return 0
    }
    PlayerQueue__sinit = 1
    Object__clinit()
    PlayerQueue__sv_TOTAL = jr_literal(&jls_9ed2f60d24b5, "Sounds In Queue: ")
    return 0
    return 0
}
func PlayerQueue__initFields(this int64) int64 {
    PlayerQueue__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PlayerQueue__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlayerQueue__init_1(this int64, p_max int64) int64 {
    var l_max int64 = p_max
    _ = l_max
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PlayerQueue__initFields(this)
        PlayerQueue__uset_max(this, l_max)
    return 0
    return 0
}
func PlayerQueue__new_1(p_max int64) int64 {
    PlayerQueue__clinit()
    var this int64 = jnew(jcid_PlayerQueue, jsize_PlayerQueue)
    _ = this
    PlayerQueue__init_1(this, p_max)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlayerQueue__m_add_1__pO(this int64, p_sound int64) int64 {
    var l_sound int64 = p_sound
    _ = l_sound
        for {
            if jt(jnot(jm_contains_1__hO__xSound(PlayerQueue__uget_list(this), l_sound))) {
                jm_add_1__hO__xSound(PlayerQueue__uget_list(this), l_sound)
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_put_3__hSOS(jgetf_EXCEPTION(PlayerQueue__uget_commonStrings(this)), this, jgetf_ADD(PlayerQueue__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PlayerQueue__m_process_0(this int64) int64 {
        var l_sound int64 = NoSound__s_getInstance_0()
        _ = l_sound
        if (jexc != 0) {
    return 0
    }
        for {
            var l_played int64 = 0
            _ = l_played
            if jt(jb(jm_size_0(PlayerQueue__uget_list(this)) > 0)) {
                l_sound = jm_removeAt_1__hI(PlayerQueue__uget_list(this), 0)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_sound != 0)) {
                    jm_start_0(jm_getPlayerP_0(l_sound))
                    if (jexc != 0) {
    break
    }
                }
                for jt(jb(jm_size_0(PlayerQueue__uget_list(this)) > PlayerQueue__uget_max(this))) {
                    jm_removeAt_1__hI(PlayerQueue__uget_list(this), 0)
                    if (jexc != 0) {
    break
    }
                }
                if (jexc != 0) {
    break
    }
                l_played = 1
            }
            return l_played
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_resource int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
            _ = l_resource
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_sound != 0)) {
                l_resource = jm_getResource_0(l_sound)
                if (jexc != 0) {
    return 0
    }
            }
            PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_EXCEPTION_LABEL(PlayerQueue__uget_commonStrings(this))), l_resource)), this, jgetf_PROCESS(PlayerQueue__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            return 0
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PlayerQueue__m_clear_0(this int64) int64 {
        jm_clear_0(PlayerQueue__uget_list(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PlayerQueue__m_toString_0(this int64) int64 {
        return jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), PlayerQueue__sget_TOTAL()), jm_size_0(PlayerQueue__uget_list(this))))
    return 0
    return 0
}
var jls_9ed2f60d24b5 int64 = 0


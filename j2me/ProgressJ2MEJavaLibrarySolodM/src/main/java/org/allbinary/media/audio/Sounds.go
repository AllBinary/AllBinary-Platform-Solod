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

// jclass Sounds extends Object
// jfield Sounds logUtil commonStrings soundStrings soundsFactoryInterface
var Sounds__sinit int64 = 0
func Sounds__clinit() int64 {
    if (Sounds__sinit != 0) {
        return 0
    }
    Sounds__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Sounds__initFields(this int64) int64 {
    Sounds__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Sounds__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Sounds__uset_soundStrings(this, SoundStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Sounds__init_1(this int64, p_soundsFactoryInterface int64) int64 {
    var l_soundsFactoryInterface int64 = p_soundsFactoryInterface
    _ = l_soundsFactoryInterface
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Sounds__initFields(this)
        Sounds__uset_soundsFactoryInterface(this, l_soundsFactoryInterface)
    return 0
    return 0
}
func Sounds__new_1(p_soundsFactoryInterface int64) int64 {
    Sounds__clinit()
    var this int64 = jnew(jcid_Sounds, jsize_Sounds)
    _ = this
    Sounds__init_1(this, p_soundsFactoryInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Sounds__m_init_0(this int64) int64 {
        jm_putF_3__hSOS(Sounds__uget_logUtil(this), jgetf_START(Sounds__uget_commonStrings(this)), this, jgetf_INIT(Sounds__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        var l_commonLabels int64 = CommonLabels__s_getInstance_0()
        _ = l_commonLabels
        if (jexc != 0) {
    return 0
    }
        var l_progressCanvas int64 = ProgressCanvasFactory__s_getInstance_0()
        _ = l_progressCanvas
        if (jexc != 0) {
    return 0
    }
        jm_init_0(Sounds__uget_soundsFactoryInterface(this))
        if (jexc != 0) {
    return 0
    }
        var l_soundInterfaceArray int64 = jm_getSoundInterfaceArray_0(Sounds__uget_soundsFactoryInterface(this))
        _ = l_soundInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        var l_indexInteger int64 = 0
        _ = l_indexInteger
        var l_indexString int64 = 0
        _ = l_indexString
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N84822 bool = true
_ = jfirst_N84822
            for {
                if (!jfirst_N84822) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N84822 = false
                if (!jt(jb(l_i < jr_alen(l_soundInterfaceArray)))) {
                    break
                }
            var l_soundInterface int64 = jr_aget(l_soundInterfaceArray, l_i)
            _ = l_soundInterface
            if (jexc != 0) {
    break
    }
            if jt(jb(l_soundInterface != 0)) {
                l_indexInteger = jm_getAt_1__hI(l_smallIntegerSingletonFactory, l_i)
                if (jexc != 0) {
    break
    }
                l_indexString = jm_toString_0(l_indexInteger)
                if (jexc != 0) {
    break
    }
                jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_INDEX_LABEL(l_commonLabels))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, l_indexString)
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_SOUND(Sounds__uget_soundStrings(this)))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jm_getName_0(jr_classObject(jclass(l_soundInterface))))
                if (jexc != 0) {
    break
    }
                jm_putF_3__hSOS(Sounds__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_INIT(Sounds__uget_commonStrings(this)))
                if (jexc != 0) {
    break
    }
                jm_init_0(l_soundInterface)
                if (jexc != 0) {
    break
    }
                jm_addNormalPortion_2__hIS(l_progressCanvas, 100, jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_INIT_SOUND(Sounds__uget_soundStrings(this))), l_indexString)))
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_setInitialized_1__hZ(Sounds__uget_soundsFactoryInterface(this), 1)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Sounds__uget_logUtil(this), jgetf_END(Sounds__uget_commonStrings(this)), this, jgetf_INIT(Sounds__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Sounds__m_stopAll_0(this int64) int64 {
        jm_putF_3__hSOS(Sounds__uget_logUtil(this), jgetf_START(Sounds__uget_commonStrings(this)), this, jgetf_STOP_ALL(Sounds__uget_soundStrings(this)))
        if (jexc != 0) {
    return 0
    }
        var l_soundInterfaceArray int64 = jm_getSoundInterfaceArray_0(Sounds__uget_soundsFactoryInterface(this))
        _ = l_soundInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_progressCanvas int64 = ProgressCanvasFactory__s_getInstance_0()
        _ = l_progressCanvas
        if (jexc != 0) {
    return 0
    }
        var l_player int64 = 0
        _ = l_player
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N85779 bool = true
_ = jfirst_N85779
            for {
                if (!jfirst_N85779) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N85779 = false
                if (!jt(jb(l_index < jr_alen(l_soundInterfaceArray)))) {
                    break
                }
            if jt(jb(jr_aget(l_soundInterfaceArray, l_index) != 0)) {
                l_player = jm_getPlayerP_0(jr_aget(l_soundInterfaceArray, l_index))
                if (jexc != 0) {
    break
    }
                if jt(jb(l_player != 0)) {
                    jm_stop_0(l_player)
                    if (jexc != 0) {
    break
    }
                    jm_addPortion_3__hISI(l_progressCanvas, 100, jgetf_STOPPING_SOUND(Sounds__uget_soundStrings(this)), l_index)
                    if (jexc != 0) {
    break
    }
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Sounds__m_closeAll_0(this int64) int64 {
        jm_putF_3__hSOS(Sounds__uget_logUtil(this), jgetf_START(Sounds__uget_commonStrings(this)), this, jgetf_CLOSE_ALL(Sounds__uget_soundStrings(this)))
        if (jexc != 0) {
    return 0
    }
        var l_soundInterfaceArray int64 = jm_getSoundInterfaceArray_0(Sounds__uget_soundsFactoryInterface(this))
        _ = l_soundInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_progressCanvas int64 = ProgressCanvasFactory__s_getInstance_0()
        _ = l_progressCanvas
        if (jexc != 0) {
    return 0
    }
        var l_player int64 = 0
        _ = l_player
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N86284 bool = true
_ = jfirst_N86284
            for {
                if (!jfirst_N86284) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N86284 = false
                if (!jt(jb(l_index < jr_alen(l_soundInterfaceArray)))) {
                    break
                }
            if jt(jb(jr_aget(l_soundInterfaceArray, l_index) != 0)) {
                l_player = jm_getPlayerP_0(jr_aget(l_soundInterfaceArray, l_index))
                if (jexc != 0) {
    break
    }
                if jt(jb(l_player != 0)) {
                    jm_close_0(l_player)
                    if (jexc != 0) {
    break
    }
                    jm_addPortion_3__hISI(l_progressCanvas, 100, jgetf_CLOSING_SOUND(Sounds__uget_soundStrings(this)), l_index)
                    if (jexc != 0) {
    break
    }
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


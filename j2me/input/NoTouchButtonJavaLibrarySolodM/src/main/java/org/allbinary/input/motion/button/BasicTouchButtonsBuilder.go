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
// jpackage org.allbinary.input.motion.button

// jclass BasicTouchButtonsBuilder extends BaseTouchInput
// jfield BasicTouchButtonsBuilder logUtil
var BasicTouchButtonsBuilder__sinit int64 = 0
var BasicTouchButtonsBuilder__sv_SINGLETON int64 = 0
func BasicTouchButtonsBuilder__sget_SINGLETON() int64 {
    BasicTouchButtonsBuilder__clinit()
    return BasicTouchButtonsBuilder__sv_SINGLETON
    return 0
}
func BasicTouchButtonsBuilder__sset_SINGLETON(v int64) int64 {
    BasicTouchButtonsBuilder__clinit()
    BasicTouchButtonsBuilder__sv_SINGLETON = v
    return v
    return 0
}
func BasicTouchButtonsBuilder__clinit() int64 {
    if (BasicTouchButtonsBuilder__sinit != 0) {
        return 0
    }
    BasicTouchButtonsBuilder__sinit = 1
    BaseTouchInput__clinit()
    BasicTouchButtonsBuilder__sv_SINGLETON = BasicTouchButtonsBuilder__new_0()
    return 0
    return 0
}
func BasicTouchButtonsBuilder__initFields(this int64) int64 {
    BasicTouchButtonsBuilder__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicTouchButtonsBuilder__init_0(this int64) int64 {
    BaseTouchInput__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicTouchButtonsBuilder__initFields(this)
    return 0
}
func BasicTouchButtonsBuilder__new_0() int64 {
    BasicTouchButtonsBuilder__clinit()
    var this int64 = jnew(jcid_BasicTouchButtonsBuilder, jsize_BasicTouchButtonsBuilder)
    _ = this
    BasicTouchButtonsBuilder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicTouchButtonsBuilder__s_getInstance_0() int64 {
    BasicTouchButtonsBuilder__clinit()
        return BasicTouchButtonsBuilder__sget_SINGLETON()
    return 0
    return 0
}
func BasicTouchButtonsBuilder__m_getList_0(this int64) int64 {
        for {
            jm_putF_3__hSOS(BasicTouchButtonsBuilder__uget_logUtil(this), jgetf_START(BasicTouchButtonsBuilder__uget_commonStrings(this)), this, jgetf_GET_LIST(BasicTouchButtonsBuilder__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            var l_list int64 = BasicArrayListD__new_0()
            _ = l_list
            if (jexc != 0) {
    break
    }
            return l_list
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(BasicTouchButtonsBuilder__uget_logUtil(this), jgetf_EXCEPTION(BasicTouchButtonsBuilder__uget_commonStrings(this)), this, jgetf_GET_LIST(BasicTouchButtonsBuilder__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
            return jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


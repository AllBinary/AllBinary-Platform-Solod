// 
// AllBinary Open License Version 1 
// Copyright (c) 2007 AllBinary 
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

// jclass NoBuildingSelectedTouchButtonsBuilder extends BaseTouchInput
// jfield NoBuildingSelectedTouchButtonsBuilder logUtil
var NoBuildingSelectedTouchButtonsBuilder__sinit int64 = 0
func NoBuildingSelectedTouchButtonsBuilder__clinit() int64 {
    if (NoBuildingSelectedTouchButtonsBuilder__sinit != 0) {
        return 0
    }
    NoBuildingSelectedTouchButtonsBuilder__sinit = 1
    BaseTouchInput__clinit()
    return 0
    return 0
}
func NoBuildingSelectedTouchButtonsBuilder__initFields(this int64) int64 {
    NoBuildingSelectedTouchButtonsBuilder__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NoBuildingSelectedTouchButtonsBuilder__init_0(this int64) int64 {
    BaseTouchInput__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NoBuildingSelectedTouchButtonsBuilder__initFields(this)
    return 0
}
func NoBuildingSelectedTouchButtonsBuilder__new_0() int64 {
    NoBuildingSelectedTouchButtonsBuilder__clinit()
    var this int64 = jnew(jcid_NoBuildingSelectedTouchButtonsBuilder, jsize_NoBuildingSelectedTouchButtonsBuilder)
    _ = this
    NoBuildingSelectedTouchButtonsBuilder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NoBuildingSelectedTouchButtonsBuilder__m_getList_0(this int64) int64 {
        for {
            jm_putF_3__hSOS(NoBuildingSelectedTouchButtonsBuilder__uget_logUtil(this), jgetf_START(NoBuildingSelectedTouchButtonsBuilder__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(NoBuildingSelectedTouchButtonsBuilder__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            var l_list int64 = BasicArrayListD__new_0()
            _ = l_list
            if (jexc != 0) {
    break
    }
            jm_addAllList_1__hU(l_list, jm_getList_0(BasicTouchButtonsBuilder__new_0()))
            if (jexc != 0) {
    break
    }
            jm_addAllList_1__hU(l_list, jm_getList_0(BuildingScrollTouchButtonsBuilder__new_0()))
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
            jm_put_4__hSOSU(NoBuildingSelectedTouchButtonsBuilder__uget_logUtil(this), jgetf_EXCEPTION(NoBuildingSelectedTouchButtonsBuilder__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(NoBuildingSelectedTouchButtonsBuilder__uget_commonStrings(this)), l_e)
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


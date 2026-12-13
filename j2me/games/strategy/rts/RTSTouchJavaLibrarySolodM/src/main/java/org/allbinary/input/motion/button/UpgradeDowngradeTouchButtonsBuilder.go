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

// jclass UpgradeDowngradeTouchButtonsBuilder extends BaseTouchInput
// jfield UpgradeDowngradeTouchButtonsBuilder logUtil
var UpgradeDowngradeTouchButtonsBuilder__sinit int64 = 0
func UpgradeDowngradeTouchButtonsBuilder__clinit() int64 {
    if (UpgradeDowngradeTouchButtonsBuilder__sinit != 0) {
        return 0
    }
    UpgradeDowngradeTouchButtonsBuilder__sinit = 1
    BaseTouchInput__clinit()
    return 0
    return 0
}
func UpgradeDowngradeTouchButtonsBuilder__initFields(this int64) int64 {
    UpgradeDowngradeTouchButtonsBuilder__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UpgradeDowngradeTouchButtonsBuilder__init_0(this int64) int64 {
    BaseTouchInput__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return UpgradeDowngradeTouchButtonsBuilder__initFields(this)
    return 0
}
func UpgradeDowngradeTouchButtonsBuilder__new_0() int64 {
    UpgradeDowngradeTouchButtonsBuilder__clinit()
    var this int64 = jnew(jcid_UpgradeDowngradeTouchButtonsBuilder, jsize_UpgradeDowngradeTouchButtonsBuilder)
    _ = this
    UpgradeDowngradeTouchButtonsBuilder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpgradeDowngradeTouchButtonsBuilder__m_getList_0(this int64) int64 {
        for {
            jm_putF_3__hSOS(UpgradeDowngradeTouchButtonsBuilder__uget_logUtil(this), jgetf_START(UpgradeDowngradeTouchButtonsBuilder__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(UpgradeDowngradeTouchButtonsBuilder__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            var l_list int64 = BasicArrayListD__new_0()
            _ = l_list
            if (jexc != 0) {
    break
    }
            var l_touchButtonLocationHelper int64 = TouchButtonLocationHelper__new_0()
            _ = l_touchButtonLocationHelper
            if (jexc != 0) {
    break
    }
            var l_cellPositionFactory int64 = CellPositionFactory__s_getInstance_0()
            _ = l_cellPositionFactory
            if (jexc != 0) {
    break
    }
            var l_basicTouchButtonCellPositionFactory int64 = BasicTouchButtonCellPositionFactory__new_0()
            _ = l_basicTouchButtonCellPositionFactory
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jb(jgetf_SECOND_FROM_TOP_LEFT(l_basicTouchButtonCellPositionFactory) != jgetf_NONE(l_cellPositionFactory))) && jt(jb(jgetf_SECOND_FROM_TOP_RIGHT(l_basicTouchButtonCellPositionFactory) != jgetf_NONE(l_cellPositionFactory))))) {
                var l_commonButtons int64 = CommonButtons__s_getInstance_0()
                _ = l_commonButtons
                if (jexc != 0) {
    break
    }
                var l_UP int64 = TouchButton__s_createButton_6__hUUUUII(jgetf_SPECIAL_BUTTON_TWO(BasicTouchInputFactory__s_getInstance_0()), TouchButtonUpgradeResource__s_getInstance_0(), jgetf_NORMAL_BUTTON(l_commonButtons), jgetf_SECOND_FROM_TOP_LEFT(l_basicTouchButtonCellPositionFactory), jm_getColumnsRemainderHalf_0(l_touchButtonLocationHelper), jm_getRowsRemainderHalf_0(l_touchButtonLocationHelper))
                _ = l_UP
                if (jexc != 0) {
    break
    }
                var l_DOWN int64 = TouchButton__s_createButton_6__hUUUUII(jgetf_SPECIAL_BUTTON_ONE(BasicTouchInputFactory__s_getInstance_0()), TouchButtonDowngradeResource__s_getInstance_0(), jgetf_NORMAL_BUTTON(l_commonButtons), jgetf_SECOND_FROM_TOP_RIGHT(l_basicTouchButtonCellPositionFactory), jm_getColumnsRemainderHalf_0(l_touchButtonLocationHelper), jm_getRowsRemainderHalf_0(l_touchButtonLocationHelper))
                _ = l_DOWN
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xTouchButton(l_list, l_UP)
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xTouchButton(l_list, l_DOWN)
                if (jexc != 0) {
    break
    }
            }
            return l_list
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(UpgradeDowngradeTouchButtonsBuilder__uget_logUtil(this), jgetf_EXCEPTION(UpgradeDowngradeTouchButtonsBuilder__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(UpgradeDowngradeTouchButtonsBuilder__uget_commonStrings(this)), l_e)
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


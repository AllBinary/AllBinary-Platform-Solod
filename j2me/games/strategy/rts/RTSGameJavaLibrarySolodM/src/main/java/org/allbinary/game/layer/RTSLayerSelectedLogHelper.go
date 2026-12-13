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
// jpackage org.allbinary.game.layer

// jclass RTSLayerSelectedLogHelper extends RTSLayerLogHelper
// jfield RTSLayerSelectedLogHelper logUtil commonSeps positionStrings TRACKTO_TURNTO
var RTSLayerSelectedLogHelper__sinit int64 = 0
var RTSLayerSelectedLogHelper__sv_instanceC int64 = 0
func RTSLayerSelectedLogHelper__sget_instanceC() int64 {
    RTSLayerSelectedLogHelper__clinit()
    return RTSLayerSelectedLogHelper__sv_instanceC
    return 0
}
func RTSLayerSelectedLogHelper__sset_instanceC(v int64) int64 {
    RTSLayerSelectedLogHelper__clinit()
    RTSLayerSelectedLogHelper__sv_instanceC = v
    return v
    return 0
}
func RTSLayerSelectedLogHelper__clinit() int64 {
    if (RTSLayerSelectedLogHelper__sinit != 0) {
        return 0
    }
    RTSLayerSelectedLogHelper__sinit = 1
    RTSLayerLogHelper__clinit()
    RTSLayerSelectedLogHelper__sv_instanceC = RTSLayerSelectedLogHelper__new_0()
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__initFields(this int64) int64 {
    RTSLayerSelectedLogHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSLayerSelectedLogHelper__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSLayerSelectedLogHelper__uset_positionStrings(this, PositionStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSLayerSelectedLogHelper__uset_TRACKTO_TURNTO(this, jr_literal(&jls_a6280ed471b6, "trackTo:turnTo"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__init_0(this int64) int64 {
    RTSLayerLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RTSLayerSelectedLogHelper__initFields(this)
    return 0
}
func RTSLayerSelectedLogHelper__new_0() int64 {
    RTSLayerSelectedLogHelper__clinit()
    var this int64 = jnew(jcid_RTSLayerSelectedLogHelper, jsize_RTSLayerSelectedLogHelper)
    _ = this
    RTSLayerSelectedLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSLayerSelectedLogHelper__s_getInstance_0() int64 {
    RTSLayerSelectedLogHelper__clinit()
        return RTSLayerSelectedLogHelper__sget_instanceC()
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_setClosestGeographicMapCellHistory_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_pathsList int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_pathsList int64 = p_pathsList
    _ = l_pathsList
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(RTSLayerSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_START(CommonLabels__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_pathsList))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0d54c7496f8f, " -> "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xBasicArrayList(StringUtil__s_getInstance_0(), l_pathsList))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_d69ac7249d77, "selected: setClosestGeographicMapCellHistory"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_trackTo_5__pOOIIS(this int64, p_associatedAdvancedRTSGameLayer int64, p_nextUnvisitedPathGeographicMapCellPosition int64, p_dx int64, p_dy int64, p_reason int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_nextUnvisitedPathGeographicMapCellPosition int64 = p_nextUnvisitedPathGeographicMapCellPosition
    _ = l_nextUnvisitedPathGeographicMapCellPosition
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_reason int64 = p_reason
    _ = l_reason
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(RTSLayerSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xGeographicMapCellPosition(StringUtil__s_getInstance_0(), l_nextUnvisitedPathGeographicMapCellPosition))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DX_LABEL(RTSLayerSelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dx)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(RTSLayerSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DY_LABEL(RTSLayerSelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dy)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(RTSLayerSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_reason)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_e8fb2cf9ecb4, "selected: trackTo"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_turnTo_8__pOIIOIOZI(this int64, p_associatedAdvancedRTSGameLayer int64, p_dx int64, p_dy int64, p_angleInfo int64, p_angle int64, p_movementAngle int64, p_evading int64, p_targetAngle int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_angle int64 = p_angle
    _ = l_angle
    var l_movementAngle int64 = p_movementAngle
    _ = l_movementAngle
    var l_evading int64 = p_evading
    _ = l_evading
    var l_targetAngle int64 = p_targetAngle
    _ = l_targetAngle
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_98781cd4c4ee, " steering - "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DX_LABEL(RTSLayerSelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dx)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(RTSLayerSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DY_LABEL(RTSLayerSelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dy)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6fc4c571dc16, " angle: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_angle)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_55fbb7af89d7, " movementAngle: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_name(l_movementAngle))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_FORWARD_SLASH(RTSLayerSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendshort_1__hI(l_stringBuffer, jm_getValue_0(l_movementAngle))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_angleInfo != 0)) {
            var l_angleIncrement int64 = jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(l_angleInfo))
            _ = l_angleIncrement
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3a38ee2e1487, " angleIncrement: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendshort_1__hI(l_stringBuffer, l_angleIncrement)
            if (jexc != 0) {
    return 0
    }
        }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e4db3be791de, " Evading: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, l_evading)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_doneMoving_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_68699b456a89, " steering - done moving 0,0"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_closeEnough_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_73bf7313190c, " steering - close enough"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_movingLeft_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_2f72dd1d7371, " steering - allow movingLeft"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_movingRight_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_dc16f1d0b414, " steering - allow movingRight"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_movingUp_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_ee9cd1157009, " steering - allow movingUp"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_movingDown_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_b08ddd13d5a8, " steering - allow movingDown"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_currentMoveEnded_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_58b7325ee34d, " steering - correct angle, but movement not needed for current deltas so reseting movement angle"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_evade_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_495b9cc628cd, " steering - evade"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_rotateLeft_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_38e6de771f40, " steering - rotating left"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_rotateRight_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_97d2a9303379, " steering - rotating right"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_handle_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_movementAngle int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_movementAngle int64 = p_movementAngle
    _ = l_movementAngle
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_appendshort_1__hI(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_0a09aacbb825, " steering - movementAngle: ")), jgetf_name(l_movementAngle)), jgetf_FORWARD_SLASH(RTSLayerSelectedLogHelper__uget_commonSeps(this))), jm_getValue_0(l_movementAngle))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_noRotation_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_aaaa8a2e273b, " steering - Do not rotate"))), this, RTSLayerSelectedLogHelper__uget_TRACKTO_TURNTO(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerSelectedLogHelper__m_notOnPath_4__pOOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_geographicMapCellHistory int64, p_currentGeographicMapCellPosition int64, p_pathList int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_geographicMapCellHistory int64 = p_geographicMapCellHistory
    _ = l_geographicMapCellHistory
    var l_currentGeographicMapCellPosition int64 = p_currentGeographicMapCellPosition
    _ = l_currentGeographicMapCellPosition
    var l_pathList int64 = p_pathList
    _ = l_pathList
        var l_stringUtil int64 = StringUtil__s_getInstance_0()
        _ = l_stringUtil
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(RTSLayerSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jgetf_SPACE(CommonSeps__s_getInstance_0())), jm_getTotalVisited_0(l_geographicMapCellHistory)), jgetf_SPACE(CommonSeps__s_getInstance_0())), jm_toString_1__hO__xGeographicMapCellPosition(l_stringUtil, l_currentGeographicMapCellPosition)), jr_literal(&jls_1aa49f8004ae, " - trying to move but not on path: ")), jm_toString_1__hO__xBasicArrayList(l_stringUtil, l_pathList))), this, jr_literal(&jls_4e52b9a48288, "turnTo"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_a6280ed471b6 int64 = 0
var jls_0d54c7496f8f int64 = 0
var jls_d69ac7249d77 int64 = 0
var jls_e8fb2cf9ecb4 int64 = 0
var jls_98781cd4c4ee int64 = 0
var jls_6fc4c571dc16 int64 = 0
var jls_55fbb7af89d7 int64 = 0
var jls_3a38ee2e1487 int64 = 0
var jls_e4db3be791de int64 = 0
var jls_68699b456a89 int64 = 0
var jls_73bf7313190c int64 = 0
var jls_2f72dd1d7371 int64 = 0
var jls_dc16f1d0b414 int64 = 0
var jls_ee9cd1157009 int64 = 0
var jls_b08ddd13d5a8 int64 = 0
var jls_58b7325ee34d int64 = 0
var jls_495b9cc628cd int64 = 0
var jls_38e6de771f40 int64 = 0
var jls_97d2a9303379 int64 = 0
var jls_0a09aacbb825 int64 = 0
var jls_aaaa8a2e273b int64 = 0
var jls_1aa49f8004ae int64 = 0
var jls_4e52b9a48288 int64 = 0


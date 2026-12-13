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

// jclass RTSLayer2SelectedLogHelper extends RTSLayer2LogHelper
// jfield RTSLayer2SelectedLogHelper logUtil TRACK_TO_FIRE_OR_MOVE BUILDING_CHASE
var RTSLayer2SelectedLogHelper__sinit int64 = 0
var RTSLayer2SelectedLogHelper__sv_instanceC int64 = 0
func RTSLayer2SelectedLogHelper__sget_instanceC() int64 {
    RTSLayer2SelectedLogHelper__clinit()
    return RTSLayer2SelectedLogHelper__sv_instanceC
    return 0
}
func RTSLayer2SelectedLogHelper__sset_instanceC(v int64) int64 {
    RTSLayer2SelectedLogHelper__clinit()
    RTSLayer2SelectedLogHelper__sv_instanceC = v
    return v
    return 0
}
func RTSLayer2SelectedLogHelper__clinit() int64 {
    if (RTSLayer2SelectedLogHelper__sinit != 0) {
        return 0
    }
    RTSLayer2SelectedLogHelper__sinit = 1
    RTSLayer2LogHelper__clinit()
    RTSLayer2SelectedLogHelper__sv_instanceC = RTSLayer2SelectedLogHelper__new_0()
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__initFields(this int64) int64 {
    RTSLayer2SelectedLogHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSLayer2SelectedLogHelper__uset_TRACK_TO_FIRE_OR_MOVE(this, jr_literal(&jls_c2dd02440e89, "trackTo:fireOrMove"))
    if (jexc != 0) {
        return 0
    }
    RTSLayer2SelectedLogHelper__uset_BUILDING_CHASE(this, jr_literal(&jls_0cf36075dc13, "buildingChase"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__init_0(this int64) int64 {
    RTSLayer2LogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RTSLayer2SelectedLogHelper__initFields(this)
    return 0
}
func RTSLayer2SelectedLogHelper__new_0() int64 {
    RTSLayer2SelectedLogHelper__clinit()
    var this int64 = jnew(jcid_RTSLayer2SelectedLogHelper, jsize_RTSLayer2SelectedLogHelper)
    _ = this
    RTSLayer2SelectedLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSLayer2SelectedLogHelper__s_getInstance_0() int64 {
    RTSLayer2SelectedLogHelper__clinit()
        return RTSLayer2SelectedLogHelper__sget_instanceC()
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_steeringUp_1__pO(this int64, p_pathFindingLayerInterface int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_560ee3b5335d, " steering - Up"))), this, RTSLayer2SelectedLogHelper__uget_TRACK_TO_FIRE_OR_MOVE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_steeringFireOrStop_1__pO(this int64, p_pathFindingLayerInterface int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_4dbf68c7225b, " steering - Fire/All Stop"))), this, RTSLayer2SelectedLogHelper__uget_TRACK_TO_FIRE_OR_MOVE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingAbove_1__pO(this int64, p_pathFindingLayerInterface int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_8abc858b5074, " Building Above"))), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingChaseLeft_2__pOI(this int64, p_pathFindingLayerInterface int64, p_angle int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
    var l_angle int64 = p_angle
    _ = l_angle
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_319a724d9a00, " steering - Going Left: ")), l_angle)), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingChaseRight_2__pOI(this int64, p_pathFindingLayerInterface int64, p_angle int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
    var l_angle int64 = p_angle
    _ = l_angle
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_3607858e8058, " steering - Going Right: ")), l_angle)), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingDown_1__pO(this int64, p_pathFindingLayerInterface int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_9c8e048d4e68, " Building Below"))), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingChaseDown_2__pOI(this int64, p_pathFindingLayerInterface int64, p_angle int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
    var l_angle int64 = p_angle
    _ = l_angle
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_8ed122881ace, " steering - Going Down: ")), l_angle)), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingChaseUp_2__pOI(this int64, p_pathFindingLayerInterface int64, p_angle int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
    var l_angle int64 = p_angle
    _ = l_angle
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_adc99530b086, " steering - Going Up: ")), l_angle)), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingLeft_1__pO(this int64, p_pathFindingLayerInterface int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_1863e9daefde, " Building Left"))), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayer2SelectedLogHelper__m_buildingRight_1__pO(this int64, p_pathFindingLayerInterface int64) int64 {
    var l_pathFindingLayerInterface int64 = p_pathFindingLayerInterface
    _ = l_pathFindingLayerInterface
        jm_putF_3__hSOS(RTSLayer2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_pathFindingLayerInterface)), jr_literal(&jls_2ae51a2248d1, " Building Right"))), this, RTSLayer2SelectedLogHelper__uget_BUILDING_CHASE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_c2dd02440e89 int64 = 0
var jls_0cf36075dc13 int64 = 0
var jls_560ee3b5335d int64 = 0
var jls_4dbf68c7225b int64 = 0
var jls_8abc858b5074 int64 = 0
var jls_319a724d9a00 int64 = 0
var jls_3607858e8058 int64 = 0
var jls_9c8e048d4e68 int64 = 0
var jls_8ed122881ace int64 = 0
var jls_adc99530b086 int64 = 0
var jls_1863e9daefde int64 = 0
var jls_2ae51a2248d1 int64 = 0


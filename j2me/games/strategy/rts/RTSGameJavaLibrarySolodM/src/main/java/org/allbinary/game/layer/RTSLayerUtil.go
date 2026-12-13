// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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

// jclass RTSLayerUtil extends Object
// jfield RTSLayerUtil logUtil groupCommonFactory MAX_RELOAD_TIME
var RTSLayerUtil__sinit int64 = 0
var RTSLayerUtil__sv_instance int64 = 0
func RTSLayerUtil__sget_instance() int64 {
    RTSLayerUtil__clinit()
    return RTSLayerUtil__sv_instance
    return 0
}
func RTSLayerUtil__sset_instance(v int64) int64 {
    RTSLayerUtil__clinit()
    RTSLayerUtil__sv_instance = v
    return v
    return 0
}
func RTSLayerUtil__clinit() int64 {
    if (RTSLayerUtil__sinit != 0) {
        return 0
    }
    RTSLayerUtil__sinit = 1
    Object__clinit()
    RTSLayerUtil__sv_instance = RTSLayerUtil__new_0()
    return 0
    return 0
}
func RTSLayerUtil__initFields(this int64) int64 {
    RTSLayerUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSLayerUtil__uset_groupCommonFactory(this, GroupCommonFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RTSLayerUtil__uset_MAX_RELOAD_TIME(this, jldiv(Integer__sget_MAX_VALUE(), 100000))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSLayerUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RTSLayerUtil__initFields(this)
    return 0
}
func RTSLayerUtil__new_0() int64 {
    RTSLayerUtil__clinit()
    var this int64 = jnew(jcid_RTSLayerUtil, jsize_RTSLayerUtil)
    _ = this
    RTSLayerUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSLayerUtil__s_getInstance_0() int64 {
    RTSLayerUtil__clinit()
        return RTSLayerUtil__sget_instance()
    return 0
    return 0
}
func RTSLayerUtil__m_createWeaponProperties_3__pOII(this int64, p_weaponProperties int64, p_currentLevel int64, p_lastLevel int64) int64 {
    var l_weaponProperties int64 = p_weaponProperties
    _ = l_weaponProperties
    var l_currentLevel int64 = p_currentLevel
    _ = l_currentLevel
    var l_lastLevel int64 = p_lastLevel
    _ = l_lastLevel
        var l_reloadTime int64 = jm_getReloadTime_0(l_weaponProperties)
        _ = l_reloadTime
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_lastLevel > l_currentLevel)) {
            l_reloadTime = jladd(l_reloadTime, 50)
        } else if jt(jb(l_lastLevel < l_currentLevel)) {
            l_reloadTime = jlsub(l_reloadTime, 50)
        }
        var l_newWeaponProperties int64 = WeaponProperties__new_5(l_reloadTime, jm_getTargetingTime_0(l_weaponProperties), jm_getUnscaled_0(jm_getSpeed_0(l_weaponProperties)), ji(jidiv(jm_getDamage_0(l_weaponProperties), l_lastLevel) * l_currentLevel), jm_getDissipation_0(l_weaponProperties))
        _ = l_newWeaponProperties
        if (jexc != 0) {
    return 0
    }
        return l_newWeaponProperties
    return 0
    return 0
}
func RTSLayerUtil__m_downgrade_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_setLevel_1__hI(l_rtsLayer, ji(jm_getLevel_0(l_rtsLayer) - 1))
        if (jexc != 0) {
    return 0
    }
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_rtsLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_partInterface int64 = 0
        _ = l_partInterface
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N80758 bool = true
_ = jfirst_N80758
            for {
                jfirst_N80758 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_partInterface = jr_aget(l_partInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            jm_setWeaponProperties_1__hO(l_partInterface, jm_createWeaponProperties_3__hUII(this, jm_getWeaponProperties_0(l_partInterface), jm_getLevel_0(l_rtsLayer), ji(jm_getLevel_0(l_rtsLayer) + 1)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_select_0(l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerUtil__m_upgrade_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_setLevel_1__hI(l_rtsLayer, ji(jm_getLevel_0(l_rtsLayer) + 1))
        if (jexc != 0) {
    return 0
    }
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_rtsLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_partInterface int64 = 0
        _ = l_partInterface
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N81212 bool = true
_ = jfirst_N81212
            for {
                jfirst_N81212 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_partInterface = jr_aget(l_partInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            jm_setWeaponProperties_1__hO(l_partInterface, jm_createWeaponProperties_3__hUII(this, jm_getWeaponProperties_0(l_partInterface), jm_getLevel_0(l_rtsLayer), ji(jm_getLevel_0(l_rtsLayer) - 1)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_select_0(l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerUtil__m_getCostExponential_1__pL(this int64, p_cost int64) int64 {
    var l_cost int64 = p_cost
    _ = l_cost
        return (jldiv((jlmul(jlmul(l_cost, l_cost), l_cost)), (jlmul(l_cost, 1000))))
    return 0
    return 0
}
func RTSLayerUtil__m_getWeaponPropertiesCost_1__pO(this int64, p_weaponProperties int64) int64 {
    var l_weaponProperties int64 = p_weaponProperties
    _ = l_weaponProperties
        var l_cost int64 = (jladd(ji(jm_getDamage_0(l_weaponProperties) + jm_getRange_0(l_weaponProperties)), (jlshr((jldiv(RTSLayerUtil__uget_MAX_RELOAD_TIME(this), jm_getReloadTime_0(l_weaponProperties))), 1))))
        _ = l_cost
        if (jexc != 0) {
    return 0
    }
        l_cost = jm_getCostExponential_1__hL(this, l_cost)
        if (jexc != 0) {
    return 0
    }
        return ji(l_cost)
    return 0
    return 0
}
func RTSLayerUtil__m_getCost_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        var l_total int64 = 0
        _ = l_total
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_rtsLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_partInterface int64 = 0
        _ = l_partInterface
        var l_weaponProperties int64 = 0
        _ = l_weaponProperties
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N82102 bool = true
_ = jfirst_N82102
            for {
                if (!jfirst_N82102) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N82102 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_partInterface = jr_aget(l_partInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            l_weaponProperties = jm_getWeaponProperties_0(l_partInterface)
            if (jexc != 0) {
    break
    }
            l_total = ji(l_total + jm_getWeaponPropertiesCost_1__hO__xWeaponProperties(this, l_weaponProperties))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_total
    return 0
    return 0
}
func RTSLayerUtil__m_getDowngradeCost_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_rtsLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_downgradeCost int64 = 0
        _ = l_downgradeCost
        var l_partInterface int64 = 0
        _ = l_partInterface
        var l_weaponProperties int64 = 0
        _ = l_weaponProperties
        var l_downgradeWeaponCost int64 = 0
        _ = l_downgradeWeaponCost
        var l_currentWeaponCost int64 = 0
        _ = l_currentWeaponCost
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N82592 bool = true
_ = jfirst_N82592
            for {
                if (!jfirst_N82592) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N82592 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_partInterface = jr_aget(l_partInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            l_weaponProperties = jm_getWeaponProperties_0(l_partInterface)
            if (jexc != 0) {
    break
    }
            l_downgradeWeaponCost = jm_getWeaponPropertiesCost_1__hO(this, jm_createWeaponProperties_3__hOII__xWeaponProperties_int_int(this, l_weaponProperties, ji(jm_getLevel_0(l_rtsLayer) - 1), jm_getLevel_0(l_rtsLayer)))
            if (jexc != 0) {
    break
    }
            l_currentWeaponCost = jm_getWeaponPropertiesCost_1__hO__xWeaponProperties(this, l_weaponProperties)
            if (jexc != 0) {
    break
    }
            l_downgradeCost = ji(l_downgradeCost + (ji(l_currentWeaponCost - l_downgradeWeaponCost)))
            }
        }
        if (jexc != 0) {
    return 0
    }
        l_downgradeCost = jidiv(ji(l_downgradeCost * 9), 10)
        jm_putF_3__hSOS(RTSLayerUtil__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_aeead6583e50, "Total Cost: ")), l_downgradeCost)), this, jr_literal(&jls_92021f2b4073, "getDowngradeCost"))
        if (jexc != 0) {
    return 0
    }
        return l_downgradeCost
    return 0
    return 0
}
func RTSLayerUtil__m_getUpgradeCost_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        var l_upgradeCost int64 = 0
        _ = l_upgradeCost
        var l_partInterfaceArray int64 = jm_getPartInterfaceArray_0(l_rtsLayer)
        _ = l_partInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_partInterfaceArray)
        _ = l_size
        var l_partInterface int64 = 0
        _ = l_partInterface
        var l_weaponProperties int64 = 0
        _ = l_weaponProperties
        var l_upgradedWeaponCost int64 = 0
        _ = l_upgradedWeaponCost
        var l_currentWeaponCost int64 = 0
        _ = l_currentWeaponCost
        {
            var l_index int64 = ji(l_size - 1)
        _ = l_index
            var jfirst_N83355 bool = true
_ = jfirst_N83355
            for {
                if (!jfirst_N83355) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N83355 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_partInterface = jr_aget(l_partInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            l_weaponProperties = jm_getWeaponProperties_0(l_partInterface)
            if (jexc != 0) {
    break
    }
            l_upgradedWeaponCost = jm_getWeaponPropertiesCost_1__hO(this, jm_createWeaponProperties_3__hOII__xWeaponProperties_int_int(this, l_weaponProperties, ji(jm_getLevel_0(l_rtsLayer) + 1), jm_getLevel_0(l_rtsLayer)))
            if (jexc != 0) {
    break
    }
            l_currentWeaponCost = jm_getWeaponPropertiesCost_1__hO__xWeaponProperties(this, l_weaponProperties)
            if (jexc != 0) {
    break
    }
            l_upgradeCost = ji(l_upgradeCost + (ji(l_upgradedWeaponCost - l_currentWeaponCost)))
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(RTSLayerUtil__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_aeead6583e50, "Total Cost: ")), l_upgradeCost)), this, jr_literal(&jls_43fd957b38c1, "getUpgradeCost"))
        if (jexc != 0) {
    return 0
    }
        return l_upgradeCost
    return 0
    return 0
}
func RTSLayerUtil__m_destroyAndClear_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_rtsLayer int64 = 0
        _ = l_rtsLayer
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N83874 bool = true
_ = jfirst_N83874
            for {
                if (!jfirst_N83874) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N83874 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_rtsLayer = jm_get_1__hI(l_list, l_index)
            if (jexc != 0) {
    break
    }
            jm_setDestroyed_1__hZ(l_rtsLayer, 1)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(l_list)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerUtil__m_createFakeRTSLayerHashtable_1__pO(this int64, p_baseRaceTrackGeographicMap int64) int64 {
    var l_baseRaceTrackGeographicMap int64 = p_baseRaceTrackGeographicMap
    _ = l_baseRaceTrackGeographicMap
        var l_hashtable int64 = jm_createHashtable_0(StdUtil__s_getInstance_0())
        _ = l_hashtable
        if (jexc != 0) {
    return 0
    }
        var l_layerManager int64 = FakeLayerManager__new_1(GameInfo__sget_NONE())
        _ = l_layerManager
        if (jexc != 0) {
    return 0
    }
        jm_setGeographicMapInterface_1__hA(l_layerManager, jr_aput(jr_newArray(1), 0, l_baseRaceTrackGeographicMap))
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hUO(l_hashtable, AllBinaryGameLayerManager__sget_ID(), l_layerManager)
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSU(l_hashtable, jgetf_NAME(DirectionFactory__s_getInstance_0()), jgetf_LEFT(DirectionFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hUU(l_hashtable, jgetf_ID(RTSLayerUtil__uget_groupCommonFactory(this)), jgetf_NONE_ARRAY(BasicGroupFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        return l_hashtable
    return 0
    return 0
}
var jls_aeead6583e50 int64 = 0
var jls_92021f2b4073 int64 = 0
var jls_43fd957b38c1 int64 = 0


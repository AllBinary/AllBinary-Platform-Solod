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
// jpackage org.allbinary.game.input

// jclass SelectedRTSLayersPlayerGameInput extends PlayerGameInput
// jfield SelectedRTSLayersPlayerGameInput inputProcessorArray list isSingleKeyProcessing selectedRTSLayersList preSelectedRTSLayersList paintSelectedRTSLayersList rtsPlayerLayerInterface selectRTSLayerVisitorInterface upgradeGameNotificationEvent noMoneyGameNotificationEvent downgradeGameNotificationEvent
var SelectedRTSLayersPlayerGameInput__sinit int64 = 0
func SelectedRTSLayersPlayerGameInput__clinit() int64 {
    if (SelectedRTSLayersPlayerGameInput__sinit != 0) {
        return 0
    }
    SelectedRTSLayersPlayerGameInput__sinit = 1
    PlayerGameInput__clinit()
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__initFields(this int64) int64 {
    SelectedRTSLayersPlayerGameInput__uset_inputProcessorArray(this, jr_newArray(jgetf_MAX(InputFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    SelectedRTSLayersPlayerGameInput__uset_isSingleKeyProcessing(this, jb(jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_SINGLE_KEY_REPEAT_PRESS(InputFeatureFactory__s_getInstance_0()))) || jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_SINGLE_KEY_PRESS(InputFeatureFactory__s_getInstance_0())))))
    if (jexc != 0) {
        return 0
    }
    SelectedRTSLayersPlayerGameInput__uset_selectedRTSLayersList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    SelectedRTSLayersPlayerGameInput__uset_preSelectedRTSLayersList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    SelectedRTSLayersPlayerGameInput__uset_paintSelectedRTSLayersList(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__init_5(this int64, p_towerInfoPaintable int64, p_rtsPlayerLayerInterface int64, p_list int64, p_playerInputId int64, p_selectRTSLayerVisitorFactoryInterface int64) int64 {
    var l_towerInfoPaintable int64 = p_towerInfoPaintable
    _ = l_towerInfoPaintable
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
    var l_list int64 = p_list
    _ = l_list
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
    var l_selectRTSLayerVisitorFactoryInterface int64 = p_selectRTSLayerVisitorFactoryInterface
    _ = l_selectRTSLayerVisitorFactoryInterface
        PlayerGameInput__init_3(this, l_list, BasicArrayListD__new_0(), l_playerInputId)
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerGameInput__initFields(this)
        jm_initInputProcessors_0(this)
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerGameInput__uset_rtsPlayerLayerInterface(this, l_rtsPlayerLayerInterface)
        SelectedRTSLayersPlayerGameInput__uset_list(this, l_list)
        SelectedRTSLayersPlayerGameInput__uset_selectRTSLayerVisitorInterface(this, jm_create_1__hO(l_selectRTSLayerVisitorFactoryInterface, this))
        if (jexc != 0) {
    return 0
    }
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        var l_basicColorFactory int64 = BasicColorFactory__s_getInstance_0()
        _ = l_basicColorFactory
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerGameInput__uset_upgradeGameNotificationEvent(this, GameNotificationEvent__new_5(this, jgetf_UPGRADE(RTSGameStrings__s_getInstance_0()), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 2), jgetf_PINK(l_basicColorFactory), jgetf_FALSE(BooleanFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerGameInput__uset_noMoneyGameNotificationEvent(this, GameNotificationEvent__new_5(this, jgetf_NO_MONEY(RTSGameStrings__s_getInstance_0()), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 2), jgetf_PINK(l_basicColorFactory), jgetf_FALSE(BooleanFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerGameInput__uset_downgradeGameNotificationEvent(this, GameNotificationEvent__new_5(this, jgetf_DOWNGRADE(RTSGameStrings__s_getInstance_0()), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 2), jgetf_PINK(l_basicColorFactory), jgetf_FALSE(BooleanFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__new_5(p_towerInfoPaintable int64, p_rtsPlayerLayerInterface int64, p_list int64, p_playerInputId int64, p_selectRTSLayerVisitorFactoryInterface int64) int64 {
    SelectedRTSLayersPlayerGameInput__clinit()
    var this int64 = jnew(jcid_SelectedRTSLayersPlayerGameInput, jsize_SelectedRTSLayersPlayerGameInput)
    _ = this
    SelectedRTSLayersPlayerGameInput__init_5(this, p_towerInfoPaintable, p_rtsPlayerLayerInterface, p_list, p_playerInputId, p_selectRTSLayerVisitorFactoryInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_setAllBinaryGameLayerManager_1__pO(this int64, p_allBinaryGameLayerManager int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
        var l_geographicMapCompositeInterface int64 = l_allBinaryGameLayerManager
        _ = l_geographicMapCompositeInterface
        var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
        _ = l_geographicMapInterface
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hU(SelectedRTSLayersPlayerGameInput__uget_upgradeGameNotificationEvent(this), jm_getForegroundBasicColor_0(l_geographicMapInterface))
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hU(SelectedRTSLayersPlayerGameInput__uget_noMoneyGameNotificationEvent(this), jm_getForegroundBasicColor_0(l_geographicMapInterface))
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hU(SelectedRTSLayersPlayerGameInput__uget_downgradeGameNotificationEvent(this), jm_getForegroundBasicColor_0(l_geographicMapInterface))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_isSelected_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        if jt(jm_contains_1__hO__xRTSLayer(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_rtsLayer)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_upgrade_0(this int64) int64 {
        var l_anyChanged int64 = 0
        _ = l_anyChanged
        {
            var l_index int64 = ji(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this)) - 1)
        _ = l_index
            var jfirst_N90781 bool = true
_ = jfirst_N90781
            for {
                if (!jfirst_N90781) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N90781 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_rtsLayer int64 = jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_index)
            _ = l_rtsLayer
            if (jexc != 0) {
    break
    }
            if jt(jm_isUpgradeable_0(l_rtsLayer)) {
                var l_capital int64 = jm_getCapital_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this))
                _ = l_capital
                if (jexc != 0) {
    break
    }
                var l_upgradeCost int64 = jm_getUpgradeCost_0(l_rtsLayer)
                _ = l_upgradeCost
                if (jexc != 0) {
    break
    }
                if jt(jb(l_upgradeCost <= jm_getTotalMoney_0(l_capital))) {
                    l_anyChanged = 1
                    jm_add_1__hU(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this), UpgradeSound__s_getInstance_0())
                    if (jexc != 0) {
    break
    }
                    jm_upgrade_0(l_rtsLayer)
                    if (jexc != 0) {
    break
    }
                    jm_removeMoney_1__hI(l_capital, l_upgradeCost)
                    if (jexc != 0) {
    break
    }
                    if jt(jnot(jm_implmentsArtificialIntelligenceCompositeInterface_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this)))) {
                        jm_fireEvent_1__hO(GameNotificationEventHandler__s_getInstance_0(), SelectedRTSLayersPlayerGameInput__uget_upgradeGameNotificationEvent(this))
                        if (jexc != 0) {
    break
    }
                    }
                } else {
                    jm_add_1__hU(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this), ErrorSound__s_getInstance_0())
                    if (jexc != 0) {
    break
    }
                    if jt(jnot(jm_implmentsArtificialIntelligenceCompositeInterface_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this)))) {
                        jm_fireEvent_1__hO(GameNotificationEventHandler__s_getInstance_0(), SelectedRTSLayersPlayerGameInput__uget_noMoneyGameNotificationEvent(this))
                        if (jexc != 0) {
    break
    }
                    }
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(l_anyChanged) {
            var l_rtsPlayerGameInput int64 = (jm_getPlayerGameInput_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this)))
            _ = l_rtsPlayerGameInput
            if (jexc != 0) {
    return 0
    }
            jm_updatePaintable_0(l_rtsPlayerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_downgrade_0(this int64) int64 {
        var l_anyChanged int64 = 0
        _ = l_anyChanged
        {
            var l_index int64 = jm_size_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this))
        _ = l_index
            var jfirst_N91596 bool = true
_ = jfirst_N91596
            for {
                jfirst_N91596 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            var l_rtsLayer int64 = jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_index)
            _ = l_rtsLayer
            if (jexc != 0) {
    break
    }
            if jt(jm_isDowngradeable_0(l_rtsLayer)) {
                l_anyChanged = 1
                jm_add_1__hU(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this), DowngradeSound__s_getInstance_0())
                if (jexc != 0) {
    break
    }
                var l_downgradeCost int64 = jm_getDowngradeCost_0(l_rtsLayer)
                _ = l_downgradeCost
                if (jexc != 0) {
    break
    }
                jm_downgrade_0(l_rtsLayer)
                if (jexc != 0) {
    break
    }
                var l_capital int64 = jm_getCapital_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this))
                _ = l_capital
                if (jexc != 0) {
    break
    }
                jm_addMoney_1__hI(l_capital, l_downgradeCost)
                if (jexc != 0) {
    break
    }
                if jt(jnot(jm_implmentsArtificialIntelligenceCompositeInterface_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this)))) {
                    jm_fireEvent_1__hO(GameNotificationEventHandler__s_getInstance_0(), SelectedRTSLayersPlayerGameInput__uget_downgradeGameNotificationEvent(this))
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
        if jt(l_anyChanged) {
            var l_rtsPlayerGameInput int64 = (jm_getPlayerGameInput_0(SelectedRTSLayersPlayerGameInput__uget_rtsPlayerLayerInterface(this)))
            _ = l_rtsPlayerGameInput
            if (jexc != 0) {
    return 0
    }
            jm_updatePaintable_0(l_rtsPlayerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_initInputProcessors_0(this int64) int64 {
        jr_aset(SelectedRTSLayersPlayerGameInput__uget_inputProcessorArray(this), Canvas__sget_KEY_NUM1(), SelectedRTSLayersPlayerUpgradeGameInputProcessor__new_1(this))
        if (jexc != 0) {
    return 0
    }
        jr_aset(SelectedRTSLayersPlayerGameInput__uget_inputProcessorArray(this), Canvas__sget_KEY_NUM3(), SelectedRTSLayersPlayerDowngradeGameInputProcessor__new_1(this))
        if (jexc != 0) {
    return 0
    }
        GameInputProcessorUtil__s_init_1__hA(SelectedRTSLayersPlayerGameInput__uget_inputProcessorArray(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_processInputKey_1__pI(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        if jt(jb(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this) != 0)) {
            jm_processEvent_2__hUU(jr_aget(SelectedRTSLayersPlayerGameInput__uget_inputProcessorArray(this), l_key), AllBinaryGameLayerManager__s_getNullInstance_0(), GameKeyEvent__sget_NONE())
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_processInput_1__pO(this int64, p_layerManager int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
        for {
            var l_size int64 = jm_size_0(SelectedRTSLayersPlayerGameInput__uget_list(this))
            _ = l_size
            if (jexc != 0) {
    break
    }
            var l_key int64 = 0
            _ = l_key
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N92598 bool = true
_ = jfirst_N92598
                for {
                    if (!jfirst_N92598) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N92598 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                var l_gameKeyEvent int64 = jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_list(this), l_index)
                _ = l_gameKeyEvent
                if (jexc != 0) {
    break
    }
                l_key = jm_getKey_0(l_gameKeyEvent)
                if (jexc != 0) {
    break
    }
                jm_processInputKey_1__hI(this, l_key)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            if jt(SelectedRTSLayersPlayerGameInput__uget_isSingleKeyProcessing(this)) {
                jm_clear_0(this)
                if (jexc != 0) {
    break
    }
            } else {
                jm_update_0(this)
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
            jm_put_4__hSOSU(SelectedRTSLayersPlayerGameInput__uget_logUtil(this), jgetf_EXCEPTION(SelectedRTSLayersPlayerGameInput__uget_commonStrings(this)), this, jgetf_PROCESS_INPUT(SelectedRTSLayersPlayerGameInput__uget_gameInputStrings(this)), l_e)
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
func SelectedRTSLayersPlayerGameInput__m_getSelectedBasicArrayList_0(this int64) int64 {
        return SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this)
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_addSelectedRTSLayer_1__pO(this int64, p_selectedLayer int64) int64 {
    var l_selectedLayer int64 = p_selectedLayer
    _ = l_selectedLayer
        SelectedRTSLayersPlayerGameInput__uset_paintSelectedRTSLayersList(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_selectedLayer == CollidableDestroyableDamageableLayer__s_getNullInstance_0())) {
            jm_deselectAll_0(this)
            if (jexc != 0) {
    return 0
    }
            jm_clear_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this))
            if (jexc != 0) {
    return 0
    }
        } else {
            if jt(jnot(jm_contains_1__hO__xRTSLayer(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_selectedLayer))) {
                jm_add_1__hO__xRTSLayer(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_selectedLayer)
                if (jexc != 0) {
    return 0
    }
            }
        }
        SelectedRTSLayersPlayerGameInput__uset_paintSelectedRTSLayersList(this, SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this))
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_setSelectedRTSLayer_1__pO(this int64, p_selectedLayer int64) int64 {
    var l_selectedLayer int64 = p_selectedLayer
    _ = l_selectedLayer
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b6a37b8be1e8, "Selected Layer: "))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_selectedLayer != 0)) {
            jm_append_1__hS(l_stringBuffer, jm_getName_0(l_selectedLayer))
            if (jexc != 0) {
    return 0
    }
        }
        jm_putF_3__hSOS(SelectedRTSLayersPlayerGameInput__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_85e0e7c5bca5, "setSelectedRTSLayer"))
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerGameInput__uset_paintSelectedRTSLayersList(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_visit_1__hO__xCollidableDestroyableDamageableLayer(SelectedRTSLayersPlayerGameInput__uget_selectRTSLayerVisitorInterface(this), l_selectedLayer)
        if (jexc != 0) {
    return 0
    }
        jm_deselectAll_0(this)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this)) > 0)) {
            jm_clear_0(jm_getPreSelectedRTSLayersList_0(this))
            if (jexc != 0) {
    return 0
    }
            var l_tempList int64 = jm_getPreSelectedRTSLayersList_0(this)
            _ = l_tempList
            if (jexc != 0) {
    return 0
    }
            SelectedRTSLayersPlayerGameInput__uset_preSelectedRTSLayersList(this, SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this))
            SelectedRTSLayersPlayerGameInput__uset_selectedRTSLayersList(this, l_tempList)
            jm_putF_3__hSOS(SelectedRTSLayersPlayerGameInput__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_25be24ef9d9d, "Preselected: ")), jm_toString_0(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this)))), this, jr_literal(&jls_85e0e7c5bca5, "setSelectedRTSLayer"))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_selectedLayer != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) {
            jm_add_1__hO__xCollidableDestroyableDamageableLayer(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_selectedLayer)
            if (jexc != 0) {
    return 0
    }
        }
        SelectedRTSLayersPlayerGameInput__uset_paintSelectedRTSLayersList(this, SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this))
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_getLastSelectedRtsLayer_0(this int64) int64 {
        if jt(jm_isAnyRTSLayerSelected_0(this)) {
            return jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), ji(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this)) - 1))
        } else {
            return CollidableDestroyableDamageableLayer__s_getNullInstance_0()
        }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_selectAllPreselected_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2f01bcd764da, "Select all Preselected: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(SelectedRTSLayersPlayerGameInput__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_8b5a32f2c4ce, "selectAllPreselected"))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this)) - 1)
        _ = l_index
            var jfirst_N94374 bool = true
_ = jfirst_N94374
            for {
                if (!jfirst_N94374) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N94374 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_rtsLayer int64 = jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this), l_index)
            _ = l_rtsLayer
            if (jexc != 0) {
    break
    }
            jm_select_0(l_rtsLayer)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_deselectAllPreselected_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b6bf7090e140, "Deselect all Preselected: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(SelectedRTSLayersPlayerGameInput__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_4f4ae1a45810, "deselectAllPreselected"))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this)) - 1)
        _ = l_index
            var jfirst_N94746 bool = true
_ = jfirst_N94746
            for {
                if (!jfirst_N94746) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N94746 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_rtsLayer int64 = jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this), l_index)
            _ = l_rtsLayer
            if (jexc != 0) {
    break
    }
            jm_deselect_0(l_rtsLayer)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_deselectAll_0(this int64) int64 {
        {
            var l_index int64 = ji(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this)) - 1)
        _ = l_index
            var jfirst_N94977 bool = true
_ = jfirst_N94977
            for {
                if (!jfirst_N94977) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N94977 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_rtsLayer int64 = jm_get_1__hI(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this), l_index)
            _ = l_rtsLayer
            if (jexc != 0) {
    break
    }
            jm_deselect_0(l_rtsLayer)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_isAnyRTSLayerSelected_0(this int64) int64 {
        if jt(jb(jm_size_0(SelectedRTSLayersPlayerGameInput__uget_selectedRTSLayersList(this)) == 0)) {
            return 0
        }
        return 1
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_getPaintSelectedRTSLayersList_0(this int64) int64 {
        return SelectedRTSLayersPlayerGameInput__uget_paintSelectedRTSLayersList(this)
    return 0
    return 0
}
func SelectedRTSLayersPlayerGameInput__m_getPreSelectedRTSLayersList_0(this int64) int64 {
        return SelectedRTSLayersPlayerGameInput__uget_preSelectedRTSLayersList(this)
    return 0
    return 0
}
var jls_b6a37b8be1e8 int64 = 0
var jls_85e0e7c5bca5 int64 = 0
var jls_25be24ef9d9d int64 = 0
var jls_2f01bcd764da int64 = 0
var jls_8b5a32f2c4ce int64 = 0
var jls_b6bf7090e140 int64 = 0
var jls_4f4ae1a45810 int64 = 0


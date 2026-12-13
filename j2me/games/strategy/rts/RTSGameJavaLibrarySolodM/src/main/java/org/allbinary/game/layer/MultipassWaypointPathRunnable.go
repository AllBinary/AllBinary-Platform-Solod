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

// jclass MultipassWaypointPathRunnable extends WaypointPathRunnableBase
// jfield MultipassWaypointPathRunnable logUtil basicArrayListUtil multipassState done list pathFindingInfo FIRST_RUNNABLE SECOND_RUNNABLE END_RUNNABLE ALREADY_ENDED_RUNNABLE currentPassRunnable
var MultipassWaypointPathRunnable__sinit int64 = 0
func MultipassWaypointPathRunnable__clinit() int64 {
    if (MultipassWaypointPathRunnable__sinit != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__sinit = 1
    WaypointPathRunnableBase__clinit()
    return 0
    return 0
}
func MultipassWaypointPathRunnable__initFields(this int64) int64 {
    MultipassWaypointPathRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_multipassState(this, MultipassState__new_0())
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_done(this, 0)
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_list(this, jm_getImmutableInstance_0(MultipassWaypointPathRunnable__uget_basicArrayListUtil(this)))
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_pathFindingInfo(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_FIRST_RUNNABLE(this, FirstRunnable__new_2(this, this))
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_SECOND_RUNNABLE(this, SecondRunnable__new_2(this, this))
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_END_RUNNABLE(this, EndRunnable__new_2(this, this))
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_ALREADY_ENDED_RUNNABLE(this, MultipassWaypointPathRunnable_1__new_1(this))
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__uset_currentPassRunnable(this, MultipassWaypointPathRunnable__uget_FIRST_RUNNABLE(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MultipassWaypointPathRunnable__init_0(this int64) int64 {
    WaypointPathRunnableBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable__initFields(this)
    return 0
    return 0
}
func MultipassWaypointPathRunnable__new_0() int64 {
    MultipassWaypointPathRunnable__clinit()
    var this int64 = jnew(jcid_MultipassWaypointPathRunnable, jsize_MultipassWaypointPathRunnable)
    _ = this
    MultipassWaypointPathRunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultipassWaypointPathRunnable__m_setRunning_1__pZ(this int64, p_isRunning int64) int64 {
    var l_isRunning int64 = p_isRunning
    _ = l_isRunning
        MultipassWaypointPathRunnable__uset_runningP(this, l_isRunning)
        if jt(MultipassWaypointPathRunnable__uget_runningP(this)) {
            jm_reset_0(this)
            if (jexc != 0) {
    return 0
    }
            MultipassWaypointPathRunnable__uset_done(this, 0)
        }
    return 0
    return 0
}
func MultipassWaypointPathRunnable__m_run_0(this int64) int64 {
        var l_logUtil int64 = LogUtil__s_getInstance_0()
        _ = l_logUtil
        if (jexc != 0) {
    return 0
    }
        for {
            jm_run_0(MultipassWaypointPathRunnable__uget_currentPassRunnable(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jm_setRunning_1__hZ(this, 0)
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
func MultipassWaypointPathRunnable__m_reset2_0(this int64) int64 {
        jsetf_step(MultipassWaypointPathRunnable__uget_multipassState(this), 0)
        jsetf_iteration(MultipassWaypointPathRunnable__uget_multipassState(this), 0)
        jsetf_iteration2(MultipassWaypointPathRunnable__uget_multipassState(this), 0)
        MultipassWaypointPathRunnable__uset_pathFindingInfo(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipassWaypointPathRunnable__m_finish_0(this int64) int64 {
        jm_reset2_0(this)
        if (jexc != 0) {
    return 0
    }
        MultipassWaypointPathRunnable__uset_currentPassRunnable(this, MultipassWaypointPathRunnable__uget_ALREADY_ENDED_RUNNABLE(this))
        MultipassWaypointPathRunnable__uset_done(this, 1)
    return 0
    return 0
}
func MultipassWaypointPathRunnable__m_isDone_0(this int64) int64 {
        return MultipassWaypointPathRunnable__uget_done(this)
    return 0
    return 0
}
func MultipassWaypointPathRunnable__m_reset_0(this int64) int64 {
        jm_reset2_0(this)
        if (jexc != 0) {
    return 0
    }
        MultipassWaypointPathRunnable__uset_currentPassRunnable(this, MultipassWaypointPathRunnable__uget_FIRST_RUNNABLE(this))
        MultipassWaypointPathRunnable__uset_done(this, 0)
    return 0
    return 0
}
func MultipassWaypointPathRunnable__m_processFirstRunnable_0(this int64) int64 {
        for {
            jm_start_1__hU(jm_getWaypointRunnableLogHelper_0(MultipassWaypointPathRunnable__uget_pathFindingLayer(this)), MultipassWaypointPathRunnable__uget_pathFindingLayer(this))
            if (jexc != 0) {
    break
    }
            jm_reset2_0(this)
            if (jexc != 0) {
    break
    }
            var l_geographicMapCellPosition int64 = jm_getCurrentGeographicMapCellPosition_0(MultipassWaypointPathRunnable__uget_pathFindingLayer(this))
            _ = l_geographicMapCellPosition
            if (jexc != 0) {
    break
    }
            if jt(jb(l_geographicMapCellPosition == 0)) {
                jthrow(Exception__new_1(jr_literal(&jls_df16460deb0b, "Should never be running here")))
                if (jexc != 0) {
    break
    }
            }
            MultipassWaypointPathRunnable__uset_pathFindingInfo(this, jm_getPathFindingInfo_1__hO__xGeographicMapCellPosition(jm_getWaypoint_0(jm_getWaypointBehavior_0(MultipassWaypointPathRunnable__uget_targetPathFindingLayer(this))), l_geographicMapCellPosition))
            if (jexc != 0) {
    break
    }
            var l_localPathFindingInfo int64 = MultipassWaypointPathRunnable__uget_pathFindingInfo(this)
            _ = l_localPathFindingInfo
            MultipassWaypointPathRunnable__uset_list(this, jm_getPathsList_3__hOOO(jm_getWaypoint_0(jm_getWaypointBehavior_0(MultipassWaypointPathRunnable__uget_targetPathFindingLayer(this))), l_geographicMapCellPosition, l_localPathFindingInfo, MultipassWaypointPathRunnable__uget_multipassState(this)))
            if (jexc != 0) {
    break
    }
            if jt(jb(MultipassWaypointPathRunnable__uget_list(this) != jm_getImmutableInstance_0(MultipassWaypointPathRunnable__uget_basicArrayListUtil(this)))) {
                jm_run_0(MultipassWaypointPathRunnable__uget_END_RUNNABLE(this))
                if (jexc != 0) {
    break
    }
            } else {
                MultipassWaypointPathRunnable__uset_currentPassRunnable(this, MultipassWaypointPathRunnable__uget_SECOND_RUNNABLE(this))
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(MultipassWaypointPathRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jm_setRunning_1__hZ(this, 0)
            if (jexc != 0) {
    return 0
    }
            jm_finish_0(this)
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
func MultipassWaypointPathRunnable__m_processSecondRunnable_0(this int64) int64 {
        for {
            var l_geographicMapCellPosition int64 = jm_getCurrentGeographicMapCellPosition_0(MultipassWaypointPathRunnable__uget_pathFindingLayer(this))
            _ = l_geographicMapCellPosition
            if (jexc != 0) {
    break
    }
            var l_localPathFindingInfo int64 = MultipassWaypointPathRunnable__uget_pathFindingInfo(this)
            _ = l_localPathFindingInfo
            MultipassWaypointPathRunnable__uset_list(this, jm_getPathsList_3__hOOO(jm_getWaypoint_0(jm_getWaypointBehavior_0(MultipassWaypointPathRunnable__uget_targetPathFindingLayer(this))), l_geographicMapCellPosition, l_localPathFindingInfo, MultipassWaypointPathRunnable__uget_multipassState(this)))
            if (jexc != 0) {
    break
    }
            if jt(jb(MultipassWaypointPathRunnable__uget_list(this) != jm_getImmutableInstance_0(MultipassWaypointPathRunnable__uget_basicArrayListUtil(this)))) {
                jm_run_0(MultipassWaypointPathRunnable__uget_END_RUNNABLE(this))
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
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(MultipassWaypointPathRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jm_setRunning_1__hZ(this, 0)
            if (jexc != 0) {
    return 0
    }
            jm_finish_0(this)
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
func MultipassWaypointPathRunnable__m_processEndRunnable_0(this int64) int64 {
        for {
            var l_waypointBehavior int64 = jm_getWaypointBehavior_0(MultipassWaypointPathRunnable__uget_pathFindingLayer(this))
            _ = l_waypointBehavior
            if (jexc != 0) {
    break
    }
            jm_setWaypointPathsList_1__hO(l_waypointBehavior, MultipassWaypointPathRunnable__uget_list(this))
            if (jexc != 0) {
    break
    }
            jm_end_1__hU(jm_getWaypointRunnableLogHelper_0(MultipassWaypointPathRunnable__uget_pathFindingLayer(this)), MultipassWaypointPathRunnable__uget_pathFindingLayer(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(MultipassWaypointPathRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jm_setRunning_1__hZ(this, 0)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        jm_finish_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

// jclass FirstRunnable extends ARunnable
// jfield FirstRunnable jouter multipassWaypointPathRunnable
// jouter FirstRunnable MultipassWaypointPathRunnable
var FirstRunnable__sinit int64 = 0
func FirstRunnable__clinit() int64 {
    if (FirstRunnable__sinit != 0) {
        return 0
    }
    FirstRunnable__sinit = 1
    ARunnable__clinit()
    return 0
    return 0
}
func FirstRunnable__initFields(this int64) int64 {
    return 0
    return 0
}
func FirstRunnable__init_2(this int64, p_jouter int64, p_multipassWaypointPathRunnable int64) int64 {
    FirstRunnable__uset_jouter(this, p_jouter)
    var l_multipassWaypointPathRunnable int64 = p_multipassWaypointPathRunnable
    _ = l_multipassWaypointPathRunnable
    ARunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FirstRunnable__initFields(this)
            FirstRunnable__uset_multipassWaypointPathRunnable(this, l_multipassWaypointPathRunnable)
    return 0
    return 0
}
func FirstRunnable__new_2(p_jouter int64, p_multipassWaypointPathRunnable int64) int64 {
    FirstRunnable__clinit()
    var this int64 = jnew(jcid_FirstRunnable, jsize_FirstRunnable)
    _ = this
    FirstRunnable__init_2(this, p_jouter, p_multipassWaypointPathRunnable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FirstRunnable__m_run_0(this int64) int64 {
            jm_processFirstRunnable_0(FirstRunnable__uget_multipassWaypointPathRunnable(this))
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

// jclass SecondRunnable extends ARunnable
// jfield SecondRunnable jouter multipassWaypointPathRunnable
// jouter SecondRunnable MultipassWaypointPathRunnable
var SecondRunnable__sinit int64 = 0
func SecondRunnable__clinit() int64 {
    if (SecondRunnable__sinit != 0) {
        return 0
    }
    SecondRunnable__sinit = 1
    ARunnable__clinit()
    return 0
    return 0
}
func SecondRunnable__initFields(this int64) int64 {
    return 0
    return 0
}
func SecondRunnable__init_2(this int64, p_jouter int64, p_multipassWaypointPathRunnable int64) int64 {
    SecondRunnable__uset_jouter(this, p_jouter)
    var l_multipassWaypointPathRunnable int64 = p_multipassWaypointPathRunnable
    _ = l_multipassWaypointPathRunnable
    ARunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SecondRunnable__initFields(this)
            SecondRunnable__uset_multipassWaypointPathRunnable(this, l_multipassWaypointPathRunnable)
    return 0
    return 0
}
func SecondRunnable__new_2(p_jouter int64, p_multipassWaypointPathRunnable int64) int64 {
    SecondRunnable__clinit()
    var this int64 = jnew(jcid_SecondRunnable, jsize_SecondRunnable)
    _ = this
    SecondRunnable__init_2(this, p_jouter, p_multipassWaypointPathRunnable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SecondRunnable__m_run_0(this int64) int64 {
            jm_processSecondRunnable_0(SecondRunnable__uget_multipassWaypointPathRunnable(this))
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

// jclass EndRunnable extends ARunnable
// jfield EndRunnable jouter multipassWaypointPathRunnable
// jouter EndRunnable MultipassWaypointPathRunnable
var EndRunnable__sinit int64 = 0
func EndRunnable__clinit() int64 {
    if (EndRunnable__sinit != 0) {
        return 0
    }
    EndRunnable__sinit = 1
    ARunnable__clinit()
    return 0
    return 0
}
func EndRunnable__initFields(this int64) int64 {
    return 0
    return 0
}
func EndRunnable__init_2(this int64, p_jouter int64, p_multipassWaypointPathRunnable int64) int64 {
    EndRunnable__uset_jouter(this, p_jouter)
    var l_multipassWaypointPathRunnable int64 = p_multipassWaypointPathRunnable
    _ = l_multipassWaypointPathRunnable
    ARunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    EndRunnable__initFields(this)
            EndRunnable__uset_multipassWaypointPathRunnable(this, l_multipassWaypointPathRunnable)
    return 0
    return 0
}
func EndRunnable__new_2(p_jouter int64, p_multipassWaypointPathRunnable int64) int64 {
    EndRunnable__clinit()
    var this int64 = jnew(jcid_EndRunnable, jsize_EndRunnable)
    _ = this
    EndRunnable__init_2(this, p_jouter, p_multipassWaypointPathRunnable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func EndRunnable__m_run_0(this int64) int64 {
            jm_processEndRunnable_0(EndRunnable__uget_multipassWaypointPathRunnable(this))
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

// jclass MultipassWaypointPathRunnable_1 extends ARunnable
// jfield MultipassWaypointPathRunnable_1 jouter
// jouter MultipassWaypointPathRunnable_1 MultipassWaypointPathRunnable
func MultipassWaypointPathRunnable_1__clinit() int64 {
    return 0
    return 0
}
func MultipassWaypointPathRunnable_1__initFields(this int64) int64 {
    return 0
    return 0
}
func MultipassWaypointPathRunnable_1__new_1(p_jouter int64) int64 {
    var this int64 = jnew(jcid_MultipassWaypointPathRunnable_1, jsize_MultipassWaypointPathRunnable_1)
    _ = this
    MultipassWaypointPathRunnable_1__uset_jouter(this, p_jouter)
    ARunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MultipassWaypointPathRunnable_1__initFields(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultipassWaypointPathRunnable_1__m_run_0(this int64) int64 {
            jthrow(RuntimeException__new_0())
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_df16460deb0b int64 = 0


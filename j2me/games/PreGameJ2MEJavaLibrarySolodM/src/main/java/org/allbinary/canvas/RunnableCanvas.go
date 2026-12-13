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
// jpackage org.allbinary.canvas

// jclass RunnableCanvas extends MyCanvas implements RunnableInterface
// jfield RunnableCanvas nullUtil stdUtil systemWrapper tsUtil thread currentThread running loopTimeHelper runnableCanvasRefreshHelper commonLabels threadObjectUtil SET_RUNNING IS_RUNNING THREAD NOT_EQUAL PAUSE_SLEEP START_PAUSE END_PAUSE PROCESS_LOOP_SLEEP pauseWait notified
var RunnableCanvas__sinit int64 = 0
func RunnableCanvas__clinit() int64 {
    if (RunnableCanvas__sinit != 0) {
        return 0
    }
    RunnableCanvas__sinit = 1
    MyCanvas__clinit()
    return 0
    return 0
}
func RunnableCanvas__initFields(this int64) int64 {
    RunnableCanvas__uset_nullUtil(this, NullUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_stdUtil(this, StdUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_systemWrapper(this, ABSystemWrapper__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_thread(this, NullThread__sget_NULL_THREAD())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_currentThread(this, NullThread__sget_NULL_THREAD())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_loopTimeHelper(this, TimeDelayHelper__new_1(jgetf_WAIT(NullWaitGameRunnable__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_runnableCanvasRefreshHelper(this, Processor__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_commonLabels(this, CommonLabels__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_threadObjectUtil(this, ThreadObjectUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_SET_RUNNING(this, jr_literal(&jls_5951e7ae5bac, "setRunning"))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_IS_RUNNING(this, jr_literal(&jls_cbb7fb111b32, "isRunning"))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_THREAD(this, jr_literal(&jls_5f10b54e27fe, "Thread: "))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_NOT_EQUAL(this, jr_literal(&jls_4d027b7c3856, " != "))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_PAUSE_SLEEP(this, jr_literal(&jls_395f3b24f5a6, "pause sleep"))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_START_PAUSE(this, jr_literal(&jls_e5a9f4c40f61, "start pause - game thread sleep at: "))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_END_PAUSE(this, jr_literal(&jls_ccf6cb555203, "end pause - game thread sleep at: "))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_PROCESS_LOOP_SLEEP(this, jr_literal(&jls_3886bb95b398, "processLoopSleep"))
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_pauseWait(this, 0)
    if (jexc != 0) {
        return 0
    }
    RunnableCanvas__uset_notified(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RunnableCanvas__init_3(this int64, p_commandListener int64, p_childNameList int64, p_hasParam int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_childNameList int64 = p_childNameList
    _ = l_childNameList
    var l_hasParam int64 = p_hasParam
    _ = l_hasParam
        MyCanvas__init_2(this, jgetf_UNKNOWN(CommonStrings__s_getInstance_0()), l_childNameList)
        if (jexc != 0) {
    return 0
    }
        RunnableCanvas__initFields(this)
        jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_337d91c6cac8, "RunnableCanvas delay: ")), jgetf_delay(RunnableCanvas__uget_loopTimeHelper(this)))), this, jgetf_CONSTRUCTOR(RunnableCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        RunnableCanvas__uset_runnableCanvasRefreshHelper(this, RunnableCanvasRefreshHelper__new_1(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_commandListener != 0)) {
            jm_initCommands_1__hO__xCommandListener(this, l_commandListener)
            if (jexc != 0) {
    return 0
    }
        } else if jt(l_hasParam) {
            jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jr_literal(&jls_9e4f8218db5d, "commandListener was null"), this, jr_literal(&jls_318c18ebc822, "initCommands"))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func RunnableCanvas__new_3(p_commandListener int64, p_childNameList int64, p_hasParam int64) int64 {
    RunnableCanvas__clinit()
    var this int64 = jnew(jcid_RunnableCanvas, jsize_RunnableCanvas)
    _ = this
    RunnableCanvas__init_3(this, p_commandListener, p_childNameList, p_hasParam)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RunnableCanvas__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
        jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jgetf_NOT_IMPLEMENTED(RunnableCanvas__uget_commonStrings(this)), this, jr_literal(&jls_318c18ebc822, "initCommands"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_isMainCanvas_0(this int64) int64 {
        if jt(jb(jm_getCustomCommandListener_0(this) != 0)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func RunnableCanvas__m_setThread_1__pO(this int64, p_thread int64) int64 {
    var l_thread int64 = p_thread
    _ = l_thread
        RunnableCanvas__uset_thread(this, l_thread)
    return 0
    return 0
}
func RunnableCanvas__m_setRunning_1__pZ(this int64, p_running int64) int64 {
    var l_running int64 = p_running
    _ = l_running
        RunnableCanvas__uset_running(this, l_running)
        if jt(jnot(RunnableCanvas__uget_running(this))) {
            RunnableCanvas__uset_thread(this, NullThread__sget_NULL_THREAD())
            {
                jm_notifyObject_1__hO(RunnableCanvas__uget_threadObjectUtil(this), this)
                if (jexc != 0) {
    return 0
    }
            }
        }
        jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jm_toString_0(jm_appendboolean_1__hZ(jm_append_1__hS(StringMaker__new_0(), RunnableCanvas__uget_IS_RUNNING(this)), RunnableCanvas__uget_running(this))), this, RunnableCanvas__uget_SET_RUNNING(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_isRunning_0(this int64) int64 {
        if jt(jb(RunnableCanvas__uget_thread(this) == RunnableCanvas__uget_currentThread(this))) {
            return RunnableCanvas__uget_running(this)
        } else {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, RunnableCanvas__uget_THREAD(this))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(RunnableCanvas__uget_thread(this) != 0)) {
                jm_append_1__hS(l_stringBuffer, jm_toString_0(RunnableCanvas__uget_thread(this)))
                if (jexc != 0) {
    return 0
    }
            }
            jm_append_1__hS(l_stringBuffer, RunnableCanvas__uget_NOT_EQUAL(this))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(RunnableCanvas__uget_currentThread(this) != 0)) {
                jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), RunnableCanvas__uget_currentThread(this)))
                if (jexc != 0) {
    return 0
    }
            }
            jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, RunnableCanvas__uget_IS_RUNNING(this))
            if (jexc != 0) {
    return 0
    }
            return 0
        }
    return 0
    return 0
}
func RunnableCanvas__m_getLoopTimeHelperP_0(this int64) int64 {
        return RunnableCanvas__uget_loopTimeHelper(this)
    return 0
    return 0
}
func RunnableCanvas__m_setWait_1__pI(this int64, p_wait int64) int64 {
    var l_wait int64 = p_wait
    _ = l_wait
        jsetf_delay(RunnableCanvas__uget_loopTimeHelper(this), l_wait)
        RunnableCanvas__uset_pauseWait(this, jlmul(l_wait, 3))
        jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_271d063d1b9a, "setWait - delay: ")), jgetf_delay(RunnableCanvas__uget_loopTimeHelper(this)))), this, jgetf_CONSTRUCTOR(RunnableCanvas__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_getWait_0(this int64) int64 {
        return jgetf_delay(RunnableCanvas__uget_loopTimeHelper(this))
    return 0
    return 0
}
func RunnableCanvas__m_setCurrentThread_0(this int64) int64 {
        RunnableCanvas__uset_currentThread(this, Thread__s_currentThread_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_setCurrentThreadFake_0(this int64) int64 {
        RunnableCanvas__uset_currentThread(this, RunnableCanvas__uget_thread(this))
    return 0
    return 0
}
func RunnableCanvas__m_showNotify_0(this int64) int64 {
        for {
            jm_stopWaiting_0(this)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RunnableCanvas__uget_logUtil(this), jgetf_EXCEPTION(RunnableCanvas__uget_commonStrings(this)), this, jr_literal(&jls_11e729f1d976, "showNotify"), l_e)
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
func RunnableCanvas__m_stopWaiting_0(this int64) int64 {
        RunnableCanvas__uset_notified(this, 1)
        {
            jm_notifyObject_1__hO(RunnableCanvas__uget_threadObjectUtil(this), this)
            if (jexc != 0) {
    return 0
    }
        }
        jm_repaint_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_waitOnNotify_1__pL(this int64, p_wait int64) int64 {
    var l_wait int64 = p_wait
    _ = l_wait
        if jt(jnot(RunnableCanvas__uget_notified(this))) {
            if jt(jb(l_wait > 0)) {
                jm_waitObjectFor_2__hOL(RunnableCanvas__uget_threadObjectUtil(this), this, l_wait)
                if (jexc != 0) {
    return 0
    }
            } else {
                jm_waitObject_1__hO(RunnableCanvas__uget_threadObjectUtil(this), this)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func RunnableCanvas__m_processSleep_0(this int64) int64 {
        Thread__s_sleep_1__hL(RunnableCanvas__uget_pauseWait(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_isPausable_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func RunnableCanvas__m_processGameSleep_1__pL(this int64, p_sleep int64) int64 {
    var l_sleep int64 = p_sleep
    _ = l_sleep
        Thread__s_sleep_1__hL(l_sleep)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_processLoopSleep_0(this int64) int64 {
        jm_process_0(RunnableCanvas__uget_runnableCanvasRefreshHelper(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isPaused_0(this)) {
            var l_stringMaker int64 = StringMaker__new_0()
            _ = l_stringMaker
            if (jexc != 0) {
    return 0
    }
            if jt(jb(jt(jm_isRunning_0(this)) && jt(jnot(jm_isSingleThread_0(this))))) {
                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                if (jexc != 0) {
    return 0
    }
                var l_currentTimeMillis int64 = jm_currentTimeMillis_0(RunnableCanvas__uget_systemWrapper(this))
                _ = l_currentTimeMillis
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_appendlong_1__hL(jm_append_1__hS(l_stringMaker, RunnableCanvas__uget_START_PAUSE(this)), l_currentTimeMillis), RunnableCanvas__uget_PAUSE_SLEEP(this)), RunnableCanvas__uget_pauseWait(this))), this, RunnableCanvas__uget_PROCESS_LOOP_SLEEP(this))
                if (jexc != 0) {
    return 0
    }
                for jt(jb(jt(jb(jt(jm_isPaused_0(this)) && jt(jm_isRunning_0(this)))) && jt(jnot(jm_isSingleThread_0(this))))) {
                    jm_processSleep_0(this)
                    if (jexc != 0) {
    break
    }
                    if jt(jnot(jm_isPausable_0(this))) {
                        jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                        if (jexc != 0) {
    break
    }
                        jm_putF_3__hSOS(RunnableCanvas__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(l_stringMaker, RunnableCanvas__uget_END_PAUSE(this)), l_currentTimeMillis)), this, RunnableCanvas__uget_PROCESS_LOOP_SLEEP(this))
                        if (jexc != 0) {
    break
    }
                        return 0
                    }
                }
                if (jexc != 0) {
    return 0
    }
            }
        }
        var l_elapsedTime int64 = jm_getElapsedTNT_0(RunnableCanvas__uget_loopTimeHelper(this))
        _ = l_elapsedTime
        if (jexc != 0) {
    return 0
    }
        var l_wait int64 = jgetf_delay(RunnableCanvas__uget_loopTimeHelper(this))
        _ = l_wait
        if jt(jb(l_elapsedTime > l_wait)) {
            l_elapsedTime = l_wait
        } else {
            jm_processGameSleep_1__hL(this, jlsub(l_wait, l_elapsedTime))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func RunnableCanvas__m_isSingleThread_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func RunnableCanvas__m_run_0(this int64) int64 {
        jm_setCurrentThread_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RunnableCanvas__m_end2_0(this int64) int64 {
    return 0
    return 0
}
func RunnableCanvas__m_getType_0(this int64) int64 {
        return (-1)
    return 0
    return 0
}
var jls_5951e7ae5bac int64 = 0
var jls_cbb7fb111b32 int64 = 0
var jls_5f10b54e27fe int64 = 0
var jls_4d027b7c3856 int64 = 0
var jls_395f3b24f5a6 int64 = 0
var jls_e5a9f4c40f61 int64 = 0
var jls_ccf6cb555203 int64 = 0
var jls_3886bb95b398 int64 = 0
var jls_337d91c6cac8 int64 = 0
var jls_9e4f8218db5d int64 = 0
var jls_318c18ebc822 int64 = 0
var jls_271d063d1b9a int64 = 0
var jls_11e729f1d976 int64 = 0


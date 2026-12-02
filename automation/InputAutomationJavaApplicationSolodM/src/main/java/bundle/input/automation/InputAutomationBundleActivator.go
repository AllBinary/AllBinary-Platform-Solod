//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage bundle.input.automation
// jclass InputAutomationBundleActivator extends Object implements BundleActivator InputAutomationBundleActivatorListenerInterface
// jfield InputAutomationBundleActivator logUtil commonStrings
var InputAutomationBundleActivator__sinit int64 = 0
var InputAutomationBundleActivator__sv_moduleManagementThread int64 = 0
func InputAutomationBundleActivator__sget_moduleManagementThread() int64 {
	InputAutomationBundleActivator__clinit()
	return InputAutomationBundleActivator__sv_moduleManagementThread
	return 0
}
func InputAutomationBundleActivator__sset_moduleManagementThread(v int64) int64 {
	InputAutomationBundleActivator__clinit()
	InputAutomationBundleActivator__sv_moduleManagementThread = v
	return v
	return 0
}
var InputAutomationBundleActivator__sv_bundleContext int64 = 0
func InputAutomationBundleActivator__sget_bundleContext() int64 {
	InputAutomationBundleActivator__clinit()
	return InputAutomationBundleActivator__sv_bundleContext
	return 0
}
func InputAutomationBundleActivator__sset_bundleContext(v int64) int64 {
	InputAutomationBundleActivator__clinit()
	InputAutomationBundleActivator__sv_bundleContext = v
	return v
	return 0
}
func InputAutomationBundleActivator__clinit() int64 {
	if (InputAutomationBundleActivator__sinit != 0) {
		return 0
	}
	InputAutomationBundleActivator__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationBundleActivator__initFields(this int64) int64 {
	InputAutomationBundleActivator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationBundleActivator__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationBundleActivator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InputAutomationBundleActivator__initFields(this)
	return 0
}
func InputAutomationBundleActivator__new_0() int64 {
	InputAutomationBundleActivator__clinit()
	var this int64 = jnew(jcid_InputAutomationBundleActivator, jsize_InputAutomationBundleActivator)
	_ = this
	InputAutomationBundleActivator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationBundleActivator__s_getBundleContext_0() int64 {
	InputAutomationBundleActivator__clinit()
	return InputAutomationBundleActivator__sget_bundleContext()
	return 0
	return 0
}
func InputAutomationBundleActivator__m_start_1__pO(this int64, p_bundleContext int64) int64 {
	var l_bundleContext int64 = p_bundleContext
	_ = l_bundleContext
	for {
		jm_putF_3__hSOS(InputAutomationBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationBundleActivator__uget_commonStrings(this)), this, jgetf_START(InputAutomationBundleActivator__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		InputAutomationBundleActivator__uset_bundleContext(this, l_bundleContext)
		InputAutomationBundleActivator__sset_moduleManagementThread(Thread__new_1(InputAutomationNewBundleRunnable__new_1(this)))
		if (jexc != 0) {
			break
		}
		jm_start_0(InputAutomationBundleActivator__sget_moduleManagementThread())
		if (jexc != 0) {
			break
		}
		InputAutomationJFrame__s_create_1__hO(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(InputAutomationBundleActivator__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationBundleActivator__uget_commonStrings(this)), this, jgetf_START(InputAutomationBundleActivator__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(l_e)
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
func InputAutomationBundleActivator__m_registerAsService_0(this int64) int64 {
	OSGIActivatorUtil__s_registerAsService_3__hOUS(jm_getBundleContext_0(this), InputAutomationServiceFactory__s_getInstance_0(), jm_getName_0(jr_literal(&jls_cdb2167dbad7, "InputAutomationConfigurationModuleChangeListener")))
	if (jexc != 0) {
		return 0
	}
	OSGIActivatorUtil__s_registerAsService_3__hOUS(jm_getBundleContext_0(this), InputAutomationServiceFactory__s_getInstance_0(), jm_getName_0(jr_literal(&jls_fb6074870e6d, "InputAutomationRobotChangeListener")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationBundleActivator__m_useServices_0(this int64) int64 {
	jm_process_0(InputAutomationRobotServiceConsumer__new_1(jm_getBundleContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_process_0(InputAutomationModuleServiceConsumer__new_1(jm_getBundleContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationBundleActivator__m_stop_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	jm_putF_3__hSOS(InputAutomationBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_bd87fd30e3ab, "stop"))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((InputAutomationJFrame__s_getInstance_0() != 0))) {
		InputAutomationJFrame__s_destroy_0()
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSOS(InputAutomationBundleActivator__uget_logUtil(this), jr_literal(&jls_8ac5c5b221e6, "Nothing to stop"), this, jr_literal(&jls_bd87fd30e3ab, "stop"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_cdb2167dbad7 int64 = 0
var jls_fb6074870e6d int64 = 0
var jls_bd87fd30e3ab int64 = 0
var jls_8ac5c5b221e6 int64 = 0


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
// jpackage org.allbinary.input.automation.osgi
// jclass DesktopBundle extends Object
// jfield DesktopBundle bundle
var DesktopBundle__sinit int64 = 0
var DesktopBundle__sv_DESKTOP_SYMBOLIC_NAME int64 = 0
func DesktopBundle__sget_DESKTOP_SYMBOLIC_NAME() int64 {
	DesktopBundle__clinit()
	return DesktopBundle__sv_DESKTOP_SYMBOLIC_NAME
	return 0
}
func DesktopBundle__sset_DESKTOP_SYMBOLIC_NAME(v int64) int64 {
	DesktopBundle__clinit()
	DesktopBundle__sv_DESKTOP_SYMBOLIC_NAME = v
	return v
	return 0
}
func DesktopBundle__clinit() int64 {
	if (DesktopBundle__sinit != 0) {
		return 0
	}
	DesktopBundle__sinit = 1
	Object__clinit()
	DesktopBundle__sv_DESKTOP_SYMBOLIC_NAME = jr_literal(&jls_126647dac803, "org.knopflerfish.bundle.desktop")
	return 0
	return 0
}
func DesktopBundle__initFields(this int64) int64 {
	return 0
	return 0
}
func DesktopBundle__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DesktopBundle__initFields(this)
	var l_bundleContext int64 = InputAutomationBundleActivator__s_getBundleContext_0()
	_ = l_bundleContext
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_bundleContext != 0))) {
		var l_bundleArray int64 = jm_getBundles_0(l_bundleContext)
		_ = l_bundleArray
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N67271 bool = true
			_ = jfirst_N67271
			for {
				if (!jfirst_N67271) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67271 = false
				if (!jt(jb((l_index < jr_alen(l_bundleArray))))) {
					break
				}
				var l_bundle int64 = jr_aget(l_bundleArray, l_index)
				_ = l_bundle
				if (jexc != 0) {
					break
				}
				var l_symbolicName int64 = jm_getSymbolicName_0(l_bundle)
				_ = l_symbolicName
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(l_symbolicName, DesktopBundle__sget_DESKTOP_SYMBOLIC_NAME()) == 0))) {
					DesktopBundle__uset_bundle(this, l_bundle)
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		var l_textJDialog int64 = BasicTextJDialog__new_1(jr_literal(&jls_fc0c72bf770e, "BundlContext is Null"))
		_ = l_textJDialog
		if (jexc != 0) {
			return 0
		}
		jm_setVisible_1__hZ(l_textJDialog, 1)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func DesktopBundle__new_0() int64 {
	DesktopBundle__clinit()
	var this int64 = jnew(jcid_DesktopBundle, jsize_DesktopBundle)
	_ = this
	DesktopBundle__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DesktopBundle__m_start_0(this int64) int64 {
	jm_start_0(DesktopBundle__uget_bundle(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_126647dac803 int64 = 0
var jls_fc0c72bf770e int64 = 0


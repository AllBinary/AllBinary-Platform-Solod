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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile.actions
// jclass GenericProfileActionsJPanel extends JPanel
// jfield GenericProfileActionsJPanel logUtil commonStrings genericProfileActions genericProfileActionJPanel blankGenericProfileActionJPanel deleteActionJButton genericProfileActionsJList genericProfileActionsJPanel genericProfileActionsJScrollPane newActionJButton newProfileActionJDialog newProfileActionJLabel newProfileActionJTextField okNewProfileActionJButton saveJButton
var GenericProfileActionsJPanel__sinit int64 = 0
func GenericProfileActionsJPanel__clinit() int64 {
	if (GenericProfileActionsJPanel__sinit != 0) {
		return 0
	}
	GenericProfileActionsJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func GenericProfileActionsJPanel__initFields(this int64) int64 {
	GenericProfileActionsJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionsJPanel__init_0(this int64) int64 {
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__initFields(this)
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionsJPanel__new_0() int64 {
	GenericProfileActionsJPanel__clinit()
	var this int64 = jnew(jcid_GenericProfileActionsJPanel, jsize_GenericProfileActionsJPanel)
	_ = this
	GenericProfileActionsJPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionsJPanel__m_initComponents_0(this int64) int64 {
	GenericProfileActionsJPanel__uset_newProfileActionJDialog(this, JDialog__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_newProfileActionJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_okNewProfileActionJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_newProfileActionJTextField(this, JTextField__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_genericProfileActionsJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_genericProfileActionsJScrollPane(this, JScrollPane__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_genericProfileActionsJList(this, JList__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_newActionJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_deleteActionJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_saveJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel__uset_blankGenericProfileActionJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(GenericProfileActionsJPanel__uget_newProfileActionJDialog(this), Dimension__new_2(250, 150))
	if (jexc != 0) {
		return 0
	}
	jm_setResizable_1__hZ(GenericProfileActionsJPanel__uget_newProfileActionJDialog(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionsJPanel__uget_newProfileActionJLabel(this), jr_literal(&jls_d1fe1a5f51de, "New Action Name"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionsJPanel__uget_okNewProfileActionJButton(this), jr_literal(&jls_0ee02db9c12b, "Ok"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionsJPanel__uget_okNewProfileActionJButton(this), GenericProfileActionsJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	var l_newProfileActionJDialogLayout int64 = GroupLayout__new_1(jm_getContentPane_0(GenericProfileActionsJPanel__uget_newProfileActionJDialog(this)))
	_ = l_newProfileActionJDialogLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(jm_getContentPane_0(GenericProfileActionsJPanel__uget_newProfileActionJDialog(this)), l_newProfileActionJDialogLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_newProfileActionJDialogLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_newProfileActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hII(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_newProfileActionJDialogLayout), jm_addGroup_1__hU(jm_addGroup_1__hU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_newProfileActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileActionJDialogLayout), 93, 93, 93), GenericProfileActionsJPanel__uget_okNewProfileActionJButton(this))), jm_addComponent_1__hO(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileActionJDialogLayout), 75, 75, 75), GenericProfileActionsJPanel__uget_newProfileActionJLabel(this))), jm_addComponent_4__hOUIU(jm_addGap_3__hIII(jm_createSequentialGroup_0(l_newProfileActionJDialogLayout), 29, 29, 29), GenericProfileActionsJPanel__uget_newProfileActionJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), 178, GroupLayout__sget_PREFERRED_SIZE()))), 34, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_newProfileActionJDialogLayout, jm_addGroup_2__hUU(jm_createParallelGroup_1__hU(l_newProfileActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jgetf_TRAILING(GroupLayout__sget_Alignment()), jm_addContainerGap_0(jm_addComponent_1__hO(jm_addPreferredGap_3__hUII(jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_addContainerGap_0(jm_createSequentialGroup_0(l_newProfileActionJDialogLayout)), GenericProfileActionsJPanel__uget_newProfileActionJLabel(this)), 21, 21, 21), GenericProfileActionsJPanel__uget_newProfileActionJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement()), 20, Short__sget_MAX_VALUE()), GenericProfileActionsJPanel__uget_okNewProfileActionJButton(this)))))
	if (jexc != 0) {
		return 0
	}
	jm_setPreferredSize_1__hO(GenericProfileActionsJPanel__uget_genericProfileActionsJPanel(this), Dimension__new_2(10000, 10000))
	if (jexc != 0) {
		return 0
	}
	jm_addListSelectionListener_1__hO(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this), GenericProfileActionsJPanel_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setViewportView_1__hO(GenericProfileActionsJPanel__uget_genericProfileActionsJScrollPane(this), GenericProfileActionsJPanel__uget_genericProfileActionsJList(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionsJPanel__uget_newActionJButton(this), jr_literal(&jls_ea6694867861, "New"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionsJPanel__uget_newActionJButton(this), GenericProfileActionsJPanel_3__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionsJPanel__uget_deleteActionJButton(this), jr_literal(&jls_a62d464f7d78, "Delete"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionsJPanel__uget_deleteActionJButton(this), GenericProfileActionsJPanel_4__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionsJPanel__uget_saveJButton(this), jr_literal(&jls_f71e688777e6, "Save"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionsJPanel__uget_saveJButton(this), GenericProfileActionsJPanel_5__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this), Dimension__new_2(500, 300))
	if (jexc != 0) {
		return 0
	}
	var l_blankGenericProfileActionJPanelLayout int64 = GroupLayout__new_1(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this))
	_ = l_blankGenericProfileActionJPanelLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this), l_blankGenericProfileActionJPanelLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_blankGenericProfileActionJPanelLayout, jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_blankGenericProfileActionJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 500, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_blankGenericProfileActionJPanelLayout, jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_blankGenericProfileActionJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 296, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	var l_genericProfileActionsJPanelLayout int64 = GroupLayout__new_1(GenericProfileActionsJPanel__uget_genericProfileActionsJPanel(this))
	_ = l_genericProfileActionsJPanelLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(GenericProfileActionsJPanel__uget_genericProfileActionsJPanel(this), l_genericProfileActionsJPanelLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_genericProfileActionsJPanelLayout, jm_addGroup_1__hU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_genericProfileActionsJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_4__hOUUI(jm_addPreferredGap_1__hU(jm_addComponent_4__hOUIU(jm_createSequentialGroup_0(l_genericProfileActionsJPanelLayout), GenericProfileActionsJPanel__uget_genericProfileActionsJScrollPane(this), GroupLayout__sget_PREFERRED_SIZE(), 95, GroupLayout__sget_PREFERRED_SIZE()), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), Short__sget_MAX_VALUE())), jm_addContainerGap_0(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_genericProfileActionsJPanelLayout), GenericProfileActionsJPanel__uget_newActionJButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionsJPanel__uget_deleteActionJButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionsJPanel__uget_saveJButton(this)))))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_genericProfileActionsJPanelLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_genericProfileActionsJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hUI(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_genericProfileActionsJPanelLayout), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_genericProfileActionsJPanelLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), GenericProfileActionsJPanel__uget_newActionJButton(this)), GenericProfileActionsJPanel__uget_deleteActionJButton(this)), GenericProfileActionsJPanel__uget_saveJButton(this))), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUII(jm_addComponent_4__hOIII(jm_createParallelGroup_2__hUZ(l_genericProfileActionsJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment()), 0), GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this), 0, 296, Short__sget_MAX_VALUE()), GenericProfileActionsJPanel__uget_genericProfileActionsJScrollPane(this), GroupLayout__sget_DEFAULT_SIZE(), 296, Short__sget_MAX_VALUE())), GroupLayout__sget_DEFAULT_SIZE(), Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	var l_layout int64 = GroupLayout__new_1(this)
	_ = l_layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(this, l_layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hUI(jm_addComponent_4__hOUIU(jm_createSequentialGroup_0(l_layout), GenericProfileActionsJPanel__uget_genericProfileActionsJPanel(this), GroupLayout__sget_PREFERRED_SIZE(), 596, GroupLayout__sget_PREFERRED_SIZE()), GroupLayout__sget_DEFAULT_SIZE(), Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addComponent_4__hOUIU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), GenericProfileActionsJPanel__uget_genericProfileActionsJPanel(this), GroupLayout__sget_PREFERRED_SIZE(), 336, GroupLayout__sget_PREFERRED_SIZE()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_setModel_0(this int64) int64 {
	var l_defaultListModelHelper int64 = jm_getDefaultListModelHelper_0(jm_getGenericProfileActions_0(this))
	_ = l_defaultListModelHelper
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getSize_0(jm_getListModel_0(l_defaultListModelHelper)) > 0))) {
		jm_setModel_1__hU(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this), jm_getListModel_0(l_defaultListModelHelper))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_saveJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		jm_save_0(jm_getGenericProfileActions_0(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericProfileActionsJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericProfileActionsJPanel__uget_commonStrings(this)), this, jr_literal(&jls_a2a35205eaca, "saveJButtonActionPerformed"), l_e)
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
func GenericProfileActionsJPanel__m_updateProfileActionUI_1__pS(this int64, p_profileActionNameString int64) int64 {
	var l_profileActionNameString int64 = p_profileActionNameString
	_ = l_profileActionNameString
	jm_removeAll_0(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_profileActionNameString != 0))) {
		var l_genericProfileAction int64 = jm_getAction_1__hS(jm_getGenericProfileActions_0(this), l_profileActionNameString)
		_ = l_genericProfileAction
		if (jexc != 0) {
			return 0
		}
		jm_setGenericProfileActionJPanel_1__hO(this, GenericProfileActionJPanel__new_0())
		if (jexc != 0) {
			return 0
		}
		jm_setGenericProfileAction_1__hO(jm_getGenericProfileActionJPanel_0(this), l_genericProfileAction)
		if (jexc != 0) {
			return 0
		}
		jm_updateProfileActionUI_0(jm_getGenericProfileActionJPanel_0(this))
		if (jexc != 0) {
			return 0
		}
		var l_layout int64 = jm_getLayout_0(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this))
		_ = l_layout
		if (jexc != 0) {
			return 0
		}
		jm_setHorizontalGroup_1__hU(l_layout, jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 395, Short__sget_MAX_VALUE()), jm_getGenericProfileActionJPanel_0(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))
		if (jexc != 0) {
			return 0
		}
		jm_setVerticalGroup_1__hU(l_layout, jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 256, Short__sget_MAX_VALUE()), jm_getGenericProfileActionJPanel_0(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(GenericProfileActionsJPanel__uget_logUtil(this), jr_literal(&jls_4c6abbe7894e, "Setting Configuration Profile Actions JPanel"), this, jr_literal(&jls_745e039ed024, "genericProfileActionsJListValueChanged"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_genericProfileActionsJListValueChanged_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		var l_profileActionNameString int64 = jm_getSelectedValue_0(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this))
		_ = l_profileActionNameString
		if (jexc != 0) {
			break
		}
		jm_updateProfileActionUI_1__hS(this, l_profileActionNameString)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericProfileActionsJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericProfileActionsJPanel__uget_commonStrings(this)), this, jr_literal(&jls_745e039ed024, "genericProfileActionsJListValueChanged"), l_e)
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
func GenericProfileActionsJPanel__m_okNewProfileActionJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		var l_newActionName int64 = jm_getText_0(GenericProfileActionsJPanel__uget_newProfileActionJTextField(this))
		_ = l_newActionName
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(jm_getGenericProfileActions_0(this), l_newActionName)
		if (jexc != 0) {
			break
		}
		jm_setModel_0(this)
		if (jexc != 0) {
			break
		}
		jm_setSelectedValue_2__hSZ(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this), l_newActionName, 1)
		if (jexc != 0) {
			break
		}
		jm_setVisible_1__hZ(GenericProfileActionsJPanel__uget_newProfileActionJDialog(this), 0)
		if (jexc != 0) {
			break
		}
		jm_updateProfileActionUI_1__hS(this, l_newActionName)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericProfileActionsJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericProfileActionsJPanel__uget_commonStrings(this)), this, jr_literal(&jls_1bbb4707b9a7, "okNewProfileActionJButtonActionPerformed"), l_e)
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
func GenericProfileActionsJPanel__m_deleteActionJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		var l_anyType int64 = jm_getSelectedValues_0(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75673 bool = true
			_ = jfirst_N75673
			for {
				if (!jfirst_N75673) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75673 = false
				if (!jt(jb((l_index < jr_alen(l_anyType))))) {
					break
				}
				var l_nextSelectedValueString int64 = jr_aget(l_anyType, l_index)
				_ = l_nextSelectedValueString
				if (jexc != 0) {
					break
				}
				jm_remove_1__hS(jm_getGenericProfileActions_0(this), l_nextSelectedValueString)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_selectFirstElement_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(GenericProfileActionsJPanel__uget_logUtil(this), jgetf_EXCEPTION(GenericProfileActionsJPanel__uget_commonStrings(this)), this, jr_literal(&jls_68a8faeff9f2, "deleteActionJButtonActionPerformed"), l_e)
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
func GenericProfileActionsJPanel__m_selectFirstElement_0(this int64) int64 {
	jm_setModel_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getSize_0(jm_getModel_0(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this))) > 0))) {
		jm_setSelectedValue_2__hUZ(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this), jm_getElementAt_1__hI(jm_getModel_0(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this)), 0), 1)
		if (jexc != 0) {
			return 0
		}
		jm_updateProfileActionUI_1__hO(this, jm_getElementAt_1__hI(jm_getModel_0(GenericProfileActionsJPanel__uget_genericProfileActionsJList(this)), 0))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_removeAll_0(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this))
		if (jexc != 0) {
			return 0
		}
		jm_repaint_0(GenericProfileActionsJPanel__uget_blankGenericProfileActionJPanel(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_getGenericProfileActionJPanel_0(this int64) int64 {
	return GenericProfileActionsJPanel__uget_genericProfileActionJPanel(this)
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_setGenericProfileActionJPanel_1__pO(this int64, p_genericProfileActionJPanel int64) int64 {
	var l_genericProfileActionJPanel int64 = p_genericProfileActionJPanel
	_ = l_genericProfileActionJPanel
	GenericProfileActionsJPanel__uset_genericProfileActionJPanel(this, l_genericProfileActionJPanel)
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_getGenericProfileActions_0(this int64) int64 {
	return GenericProfileActionsJPanel__uget_genericProfileActions(this)
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_setGenericProfileActions_1__pO(this int64, p_genericProfileActions int64) int64 {
	var l_genericProfileActions int64 = p_genericProfileActions
	_ = l_genericProfileActions
	GenericProfileActionsJPanel__uset_genericProfileActions(this, l_genericProfileActions)
	return 0
	return 0
}
func GenericProfileActionsJPanel__m_newActionJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setVisible_1__hZ(GenericProfileActionsJPanel__uget_newProfileActionJDialog(this), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionsJPanel_1 extends ActionListener
// jfield GenericProfileActionsJPanel_1 jouter
// jouter GenericProfileActionsJPanel_1 GenericProfileActionsJPanel
func GenericProfileActionsJPanel_1__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionsJPanel_1, jsize_GenericProfileActionsJPanel_1)
	_ = this
	GenericProfileActionsJPanel_1__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionsJPanel_1__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionsJPanel_1__u_okNewProfileActionJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionsJPanel_2 extends ListSelectionListener
// jfield GenericProfileActionsJPanel_2 jouter
// jouter GenericProfileActionsJPanel_2 GenericProfileActionsJPanel
func GenericProfileActionsJPanel_2__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionsJPanel_2, jsize_GenericProfileActionsJPanel_2)
	_ = this
	GenericProfileActionsJPanel_2__uset_jouter(this, p_jouter)
	ListSelectionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionsJPanel_2__m_valueChanged_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionsJPanel_2__u_genericProfileActionsJListValueChanged_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionsJPanel_3 extends ActionListener
// jfield GenericProfileActionsJPanel_3 jouter
// jouter GenericProfileActionsJPanel_3 GenericProfileActionsJPanel
func GenericProfileActionsJPanel_3__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_3__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionsJPanel_3, jsize_GenericProfileActionsJPanel_3)
	_ = this
	GenericProfileActionsJPanel_3__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionsJPanel_3__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionsJPanel_3__u_newActionJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionsJPanel_4 extends ActionListener
// jfield GenericProfileActionsJPanel_4 jouter
// jouter GenericProfileActionsJPanel_4 GenericProfileActionsJPanel
func GenericProfileActionsJPanel_4__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_4__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_4__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionsJPanel_4, jsize_GenericProfileActionsJPanel_4)
	_ = this
	GenericProfileActionsJPanel_4__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel_4__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionsJPanel_4__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionsJPanel_4__u_deleteActionJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionsJPanel_5 extends ActionListener
// jfield GenericProfileActionsJPanel_5 jouter
// jouter GenericProfileActionsJPanel_5 GenericProfileActionsJPanel
func GenericProfileActionsJPanel_5__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_5__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionsJPanel_5__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionsJPanel_5, jsize_GenericProfileActionsJPanel_5)
	_ = this
	GenericProfileActionsJPanel_5__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionsJPanel_5__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionsJPanel_5__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionsJPanel_5__u_saveJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_d1fe1a5f51de int64 = 0
var jls_0ee02db9c12b int64 = 0
var jls_ea6694867861 int64 = 0
var jls_a62d464f7d78 int64 = 0
var jls_f71e688777e6 int64 = 0
var jls_a2a35205eaca int64 = 0
var jls_4c6abbe7894e int64 = 0
var jls_745e039ed024 int64 = 0
var jls_1bbb4707b9a7 int64 = 0
var jls_68a8faeff9f2 int64 = 0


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
// jpackage org.allbinary.image.gui
// jclass MirrorSpriteImageJPanel extends JPanel implements ImageProcessorInputCompositeInterface
// jfield MirrorSpriteImageJPanel logUtil commonStrings imageStrings imageProcessorInput result generateJButton horizontalJCheckBox imageHeightIsFrameSizeJCheckBox jLabel2 jLayeredPane1 jPanel1 jPanel2 jPanel3 verticleJCheckBox writeOverOriginalJCheckBox
var MirrorSpriteImageJPanel__sinit int64 = 0
func MirrorSpriteImageJPanel__clinit() int64 {
	if (MirrorSpriteImageJPanel__sinit != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func MirrorSpriteImageJPanel__initFields(this int64) int64 {
	MirrorSpriteImageJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_imageStrings(this, ImageStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MirrorSpriteImageJPanel__init_1(this int64, p_imageProcessorInput int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__initFields(this)
	jm_putF_3__hSOS(MirrorSpriteImageJPanel__uget_logUtil(this), jr_literal(&jls_86170c957bd7, "Starting"), this, jgetf_CONSTRUCTOR(MirrorSpriteImageJPanel__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_imageProcessorInput(this, l_imageProcessorInput)
	return 0
	return 0
}
func MirrorSpriteImageJPanel__new_1(p_imageProcessorInput int64) int64 {
	MirrorSpriteImageJPanel__clinit()
	var this int64 = jnew(jcid_MirrorSpriteImageJPanel, jsize_MirrorSpriteImageJPanel)
	_ = this
	MirrorSpriteImageJPanel__init_1(this, p_imageProcessorInput)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MirrorSpriteImageJPanel__m_process_0(this int64) int64 {
	jm_start_0(MirrorSpriteImageJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MirrorSpriteImageJPanel__m_initComponents_0(this int64) int64 {
	MirrorSpriteImageJPanel__uset_jLayeredPane1(this, JLayeredPane__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_jPanel1(this, MirrorSpriteImageJPanel_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_jPanel2(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_imageHeightIsFrameSizeJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_horizontalJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_verticleJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_writeOverOriginalJCheckBox(this, JCheckBox__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_generateJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_jPanel3(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel__uset_jLabel2(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_jPanel1Layout int64 = GroupLayout__new_1(MirrorSpriteImageJPanel__uget_jPanel1(this))
	_ = l_jPanel1Layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(MirrorSpriteImageJPanel__uget_jPanel1(this), l_jPanel1Layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_jPanel1Layout, jm_add_3__hIII(jm_createParallelGroup_1__hU(l_jPanel1Layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), 0, 507, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_jPanel1Layout, jm_add_3__hIII(jm_createParallelGroup_1__hU(l_jPanel1Layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), 0, 230, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(MirrorSpriteImageJPanel__uget_imageHeightIsFrameSizeJCheckBox(this), 1)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MirrorSpriteImageJPanel__uget_imageHeightIsFrameSizeJCheckBox(this), jr_literal(&jls_5befafc5ffec, "Image Height Is Frame Size"))
	if (jexc != 0) {
		return 0
	}
	jm_setEnabled_1__hZ(MirrorSpriteImageJPanel__uget_imageHeightIsFrameSizeJCheckBox(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MirrorSpriteImageJPanel__uget_imageHeightIsFrameSizeJCheckBox(this), MirrorSpriteImageJPanel_3__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(MirrorSpriteImageJPanel__uget_horizontalJCheckBox(this), 1)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MirrorSpriteImageJPanel__uget_horizontalJCheckBox(this), jr_literal(&jls_9b7b67395cc0, "Horizontal"))
	if (jexc != 0) {
		return 0
	}
	jm_setEnabled_1__hZ(MirrorSpriteImageJPanel__uget_horizontalJCheckBox(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MirrorSpriteImageJPanel__uget_verticleJCheckBox(this), jr_literal(&jls_5adf46483930, "Verticle"))
	if (jexc != 0) {
		return 0
	}
	jm_setEnabled_1__hZ(MirrorSpriteImageJPanel__uget_verticleJCheckBox(this), 0)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MirrorSpriteImageJPanel__uget_writeOverOriginalJCheckBox(this), jr_literal(&jls_586e1e6de8a1, "Write Over Original"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MirrorSpriteImageJPanel__uget_generateJButton(this), jr_literal(&jls_88d8fb5c552c, "Generate"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MirrorSpriteImageJPanel__uget_generateJButton(this), MirrorSpriteImageJPanel_4__new_1(this))
	if (jexc != 0) {
		return 0
	}
	var l_jPanel2Layout int64 = GroupLayout__new_1(MirrorSpriteImageJPanel__uget_jPanel2(this))
	_ = l_jPanel2Layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(MirrorSpriteImageJPanel__uget_jPanel2(this), l_jPanel2Layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_jPanel2Layout, jm_add_1__hU(jm_createParallelGroup_1__hU(l_jPanel2Layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jm_add_1__hO(jm_addPreferredGap_1__hU(jm_add_1__hO(jm_addPreferredGap_1__hU(jm_add_1__hO(jm_addPreferredGap_1__hU(jm_add_1__hO(jm_addPreferredGap_1__hU(jm_add_1__hO(jm_addContainerGap_2__hUI(jm_createSequentialGroup_0(l_jPanel2Layout), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), Short__sget_MAX_VALUE()), MirrorSpriteImageJPanel__uget_verticleJCheckBox(this)), jgetf_UNRELATED(jgetf_LayoutStyle(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_horizontalJCheckBox(this)), jgetf_RELATED(jgetf_LayoutStyle(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_imageHeightIsFrameSizeJCheckBox(this)), jgetf_RELATED(jgetf_LayoutStyle(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_writeOverOriginalJCheckBox(this)), jgetf_RELATED(jgetf_LayoutStyle(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_generateJButton(this))))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_jPanel2Layout, jm_add_1__hU(jm_createParallelGroup_1__hU(l_jPanel2Layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jm_addContainerGap_0(jm_add_1__hU(jm_createSequentialGroup_0(l_jPanel2Layout), jm_add_4__hOUIU(jm_add_1__hO(jm_add_1__hO(jm_add_1__hO(jm_add_4__hOUUI(jm_createParallelGroup_1__hI(l_jPanel2Layout, jgetf_BASELINE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_imageHeightIsFrameSizeJCheckBox(this), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), Short__sget_MAX_VALUE()), MirrorSpriteImageJPanel__uget_horizontalJCheckBox(this)), MirrorSpriteImageJPanel__uget_verticleJCheckBox(this)), MirrorSpriteImageJPanel__uget_writeOverOriginalJCheckBox(this)), MirrorSpriteImageJPanel__uget_generateJButton(this), jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), 25, jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))))))))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MirrorSpriteImageJPanel__uget_jLabel2(this), jr_literal(&jls_bf862e06eef5, "Results:"))
	if (jexc != 0) {
		return 0
	}
	var l_jPanel3Layout int64 = GroupLayout__new_1(MirrorSpriteImageJPanel__uget_jPanel3(this))
	_ = l_jPanel3Layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(MirrorSpriteImageJPanel__uget_jPanel3(this), l_jPanel3Layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_jPanel3Layout, jm_add_1__hU(jm_createParallelGroup_1__hU(l_jPanel3Layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jm_addContainerGap_2__hII(jm_add_1__hO(jm_createSequentialGroup_0(l_jPanel3Layout), MirrorSpriteImageJPanel__uget_jLabel2(this)), 448, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_jPanel3Layout, jm_add_1__hO(jm_createParallelGroup_1__hU(l_jPanel3Layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_jLabel2(this)))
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
	jm_setHorizontalGroup_1__hU(l_layout, jm_add_1__hU(jm_add_4__hOUUI(jm_add_2__hUU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jgetf_TRAILING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jm_addContainerGap_0(jm_add_4__hOUUI(jm_addContainerGap_0(jm_createSequentialGroup_0(l_layout)), MirrorSpriteImageJPanel__uget_jPanel3(this), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), Short__sget_MAX_VALUE()))), MirrorSpriteImageJPanel__uget_jPanel1(this), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), Short__sget_MAX_VALUE()), jm_addContainerGap_2__hUI(jm_add_4__hOUUU(jm_createSequentialGroup_0(l_layout), MirrorSpriteImageJPanel__uget_jPanel2(this), jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_add_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jm_add_4__hOUUI(jm_addPreferredGap_1__hU(jm_add_4__hOUUU(jm_addPreferredGap_1__hU(jm_add_4__hOUIU(jm_createSequentialGroup_0(l_layout), MirrorSpriteImageJPanel__uget_jPanel2(this), jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), 25, jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jgetf_RELATED(jgetf_LayoutStyle(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_jPanel3(this), jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_PREFERRED_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop())))), jgetf_RELATED(jgetf_LayoutStyle(jgetf_layout(org__sget_jdesktop())))), MirrorSpriteImageJPanel__uget_jPanel1(this), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), jgetf_DEFAULT_SIZE(jgetf_GroupLayout(jgetf_layout(org__sget_jdesktop()))), Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MirrorSpriteImageJPanel__m_generateJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_process_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MirrorSpriteImageJPanel__m_imageHeightIsFrameSizeJCheckBoxActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	return 0
	return 0
}
func MirrorSpriteImageJPanel__m_getImageProcessorInput_0(this int64) int64 {
	return MirrorSpriteImageJPanel__uget_imageProcessorInput(this)
	return 0
	return 0
}
func MirrorSpriteImageJPanel__m_setImageProcessorInput_1__pO(this int64, p_imageProcessorInput int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	MirrorSpriteImageJPanel__uset_imageProcessorInput(this, l_imageProcessorInput)
	return 0
	return 0
}
// jclass MirrorSpriteImageJPanel_1 extends Thread
// jfield MirrorSpriteImageJPanel_1 jouter
// jouter MirrorSpriteImageJPanel_1 MirrorSpriteImageJPanel
func MirrorSpriteImageJPanel_1__clinit() int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MirrorSpriteImageJPanel_1, jsize_MirrorSpriteImageJPanel_1)
	_ = this
	MirrorSpriteImageJPanel_1__uset_jouter(this, p_jouter)
	Thread__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MirrorSpriteImageJPanel_1__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		var l_generatedBufferedImageArray int64 = 0
		_ = l_generatedBufferedImageArray
		var l_imageProcessorInput int64 = jm_getImageProcessorInput_0(MirrorSpriteImageJPanel_1__uget_jouter(this))
		_ = l_imageProcessorInput
		if (jexc != 0) {
			break
		}
		var l_bufferedImageArray int64 = jm_getBufferedImageArray_0(l_imageProcessorInput)
		_ = l_bufferedImageArray
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71631 bool = true
			_ = jfirst_N71631
			for {
				if (!jfirst_N71631) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71631 = false
				if (!jt(jb((l_index < jr_alen(l_bufferedImageArray))))) {
					break
				}
				l_generatedBufferedImageArray = jm_getImages_3__hOUU(MirrorImageUtil__s_getInstance_0(), jr_aget(l_bufferedImageArray, l_index), jm_isSelected_0(MirrorSpriteImageJPanel_1__uget_verticleJCheckBox(this)), jm_isSelected_0(MirrorSpriteImageJPanel_1__uget_horizontalJCheckBox(this)))
				if (jexc != 0) {
					break
				}
				MirrorSpriteImageJPanel_1__uset_result(this, jm_createSpriteImage_1__hA(BufferedImageUtil2__s_getInstance_0(), l_generatedBufferedImageArray))
				if (jexc != 0) {
					break
				}
				jm_repaint_0(jm_getParent_0(MirrorSpriteImageJPanel_1__uget_jouter(this)))
				if (jexc != 0) {
					break
				}
				var l_file int64 = jr_aget(jm_getFiles_0(l_imageProcessorInput), l_index)
				_ = l_file
				if (jexc != 0) {
					break
				}
				if jt(jnot(jm_isSelected_0(MirrorSpriteImageJPanel_1__uget_writeOverOriginalJCheckBox(this)))) {
					var l_filePath int64 = jm_getAbsolutePath_0(l_file)
					_ = l_filePath
					if (jexc != 0) {
						break
					}
					var l_extensionIndex int64 = jm_indexOf_1__hS(l_filePath, jgetf_PNG_EXTENSION(MirrorSpriteImageJPanel_1__uget_imageStrings(this)))
					_ = l_extensionIndex
					if (jexc != 0) {
						break
					}
					l_filePath = jr_concat(jr_concat(jm_substring_2__hII(l_filePath, 0, l_extensionIndex), jr_literal(&jls_c69cba6a4141, "_mirror")), jgetf_PNG_EXTENSION(MirrorSpriteImageJPanel_1__uget_imageStrings(this)))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(l_logUtil, jr_concat(jr_literal(&jls_25b8cd7638a1, "Renamed File: "), l_filePath), this, jgetf_RUN(MirrorSpriteImageJPanel_1__uget_commonStrings(this)))
					if (jexc != 0) {
						break
					}
					l_file = File__new_1(l_filePath)
					if (jexc != 0) {
						break
					}
				}
				var l_isWritten int64 = ImageIO__s_write_3__hOSO(MirrorSpriteImageJPanel_1__uget_result(this), jgetf_PNG(MirrorSpriteImageJPanel_1__uget_imageStrings(this)), l_file)
				_ = l_isWritten
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(l_logUtil, jr_concat(jr_concat(jr_concat(jr_literal(&jls_76a51e7b722f, "File: "), jr_strOf(l_file)), jr_literal(&jls_cb047d13aa56, " Wrote: ")), jr_strOfBool(l_isWritten)), this, jgetf_RUN(MirrorSpriteImageJPanel_1__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(MirrorSpriteImageJPanel_1__uget_commonStrings(this)), this, jgetf_RUN(MirrorSpriteImageJPanel_1__uget_commonStrings(this)), l_e)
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
// jclass MirrorSpriteImageJPanel_2 extends JPanel
// jfield MirrorSpriteImageJPanel_2 jouter
// jouter MirrorSpriteImageJPanel_2 MirrorSpriteImageJPanel
func MirrorSpriteImageJPanel_2__clinit() int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MirrorSpriteImageJPanel_2, jsize_MirrorSpriteImageJPanel_2)
	_ = this
	MirrorSpriteImageJPanel_2__uset_jouter(this, p_jouter)
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MirrorSpriteImageJPanel_2__m_paint_1__pO(this int64, p_graphics int64) int64 {
	var l_graphics int64 = p_graphics
	_ = l_graphics
	if jt(jb((MirrorSpriteImageJPanel_2__uget_result(this) != 0))) {
		jm_drawImage_6__hUIIUUN(l_graphics, MirrorSpriteImageJPanel_2__uget_result(this), 0, 0, jm_getWidth_1__hN(MirrorSpriteImageJPanel_2__uget_result(this), 0), jm_getHeight_1__hN(MirrorSpriteImageJPanel_2__uget_result(this), 0), 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
// jclass MirrorSpriteImageJPanel_3 extends ActionListener
// jfield MirrorSpriteImageJPanel_3 jouter
// jouter MirrorSpriteImageJPanel_3 MirrorSpriteImageJPanel
func MirrorSpriteImageJPanel_3__clinit() int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_3__initFields(this int64) int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MirrorSpriteImageJPanel_3, jsize_MirrorSpriteImageJPanel_3)
	_ = this
	MirrorSpriteImageJPanel_3__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MirrorSpriteImageJPanel_3__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MirrorSpriteImageJPanel_3__u_imageHeightIsFrameSizeJCheckBoxActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MirrorSpriteImageJPanel_4 extends ActionListener
// jfield MirrorSpriteImageJPanel_4 jouter
// jouter MirrorSpriteImageJPanel_4 MirrorSpriteImageJPanel
func MirrorSpriteImageJPanel_4__clinit() int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_4__initFields(this int64) int64 {
	return 0
	return 0
}
func MirrorSpriteImageJPanel_4__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MirrorSpriteImageJPanel_4, jsize_MirrorSpriteImageJPanel_4)
	_ = this
	MirrorSpriteImageJPanel_4__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MirrorSpriteImageJPanel_4__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MirrorSpriteImageJPanel_4__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MirrorSpriteImageJPanel_4__u_generateJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_86170c957bd7 int64 = 0
var jls_5befafc5ffec int64 = 0
var jls_9b7b67395cc0 int64 = 0
var jls_5adf46483930 int64 = 0
var jls_586e1e6de8a1 int64 = 0
var jls_88d8fb5c552c int64 = 0
var jls_bf862e06eef5 int64 = 0
var jls_c69cba6a4141 int64 = 0
var jls_25b8cd7638a1 int64 = 0
var jls_76a51e7b722f int64 = 0
var jls_cb047d13aa56 int64 = 0


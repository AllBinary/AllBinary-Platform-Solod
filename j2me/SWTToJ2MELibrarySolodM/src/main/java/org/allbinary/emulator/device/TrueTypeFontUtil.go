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
// jpackage org.allbinary.emulator.device

// jclass TrueTypeFontUtil extends TrueTypeFontUtilBase
// jfield TrueTypeFontUtil preResourceImageUtil widthFloatArray fontImage widthScale
var TrueTypeFontUtil__sinit int64 = 0
var TrueTypeFontUtil__sv_instance int64 = 0
func TrueTypeFontUtil__sget_instance() int64 {
    TrueTypeFontUtil__clinit()
    return TrueTypeFontUtil__sv_instance
    return 0
}
func TrueTypeFontUtil__sset_instance(v int64) int64 {
    TrueTypeFontUtil__clinit()
    TrueTypeFontUtil__sv_instance = v
    return v
    return 0
}
func TrueTypeFontUtil__clinit() int64 {
    if (TrueTypeFontUtil__sinit != 0) {
        return 0
    }
    TrueTypeFontUtil__sinit = 1
    TrueTypeFontUtilBase__clinit()
    TrueTypeFontUtil__sv_instance = TrueTypeFontUtil__new_0()
    return 0
    return 0
}
func TrueTypeFontUtil__initFields(this int64) int64 {
    TrueTypeFontUtil__uset_preResourceImageUtil(this, PreResourceImageUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TrueTypeFontUtil__uset_fontImage(this, OpenGLESImage__sget_NULL_OPENGL_IMAGE())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TrueTypeFontUtil__s_getInstance_0() int64 {
    TrueTypeFontUtil__clinit()
        return TrueTypeFontUtil__sget_instance()
    return 0
    return 0
}
func TrueTypeFontUtil__init_0(this int64) int64 {
        TrueTypeFontUtilBase__init_1(this, 2)
        if (jexc != 0) {
    return 0
    }
        TrueTypeFontUtil__initFields(this)
        if jt(AvianUtil__s_isAvian_0()) {
            TrueTypeFontUtil__uset_widthFloatArray(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(111), 0, jd(1504.0)), 1, jd(967.0)), 2, jd(527.0)), 3, jd(961.0)), 4, jd(957.0)), 5, jd(1087.0)), 6, jd(920.0)), 7, jd(954.0)), 8, jd(973.0)), 9, jd(961.0)), 10, jd(955.0)), 11, jd(1296.0)), 12, jd(1013.0)), 13, jd(1106.0)), 14, jd(1167.0)), 15, jd(815.0)), 16, jd(815.0)), 17, jd(1216.0)), 18, jd(1110.0)), 19, jd(170.0)), 20, jd(520.0)), 21, jd(1056.0)), 22, jd(815.0)), 23, jd(1448.0)), 24, jd(1142.0)), 25, jd(1345.0)), 26, jd(927.0)), 27, jd(1345.0)), 28, jd(1030.0)), 29, jd(920.0)), 30, jd(1096.0)), 31, jd(1119.0)), 32, jd(1219.0)), 33, jd(1841.0)), 34, jd(1166.0)), 35, jd(1147.0)), 36, jd(1005.0)), 37, jd(879.0)), 38, jd(965.0)), 39, jd(792.0)), 40, jd(964.0)), 41, jd(927.0)), 42, jd(753.0)), 43, jd(1034.0)), 44, jd(916.0)), 45, jd(196.0)), 46, jd(469.0)), 47, jd(877.0)), 48, jd(166.0)), 49, jd(1563.0)), 50, jd(916.0)), 51, jd(1007.0)), 52, jd(965.0)), 53, jd(964.0)), 54, jd(631.0)), 55, jd(777.0)), 56, jd(649.0)), 57, jd(917.0)), 58, jd(1026.0)), 59, jd(1548.0)), 60, jd(993.0)), 61, jd(1028.0)), 62, jd(795.0)), 63, jd(241.0)), 64, jd(798.0)), 65, jd(241.0)), 66, jd(905.0)), 67, jd(1477.0)), 68, jd(393.0)), 69, jd(961.0)), 70, jd(961.0)), 71, jd(961.0)), 72, jd(961.0)), 73, jd(555.0)), 74, jd(1029.0)), 75, jd(1010.0)), 76, jd(1378.0)), 77, jd(952.0)), 78, jd(952.0)), 79, jd(952.0)), 80, jd(952.0)), 81, jd(463.0)), 82, jd(463.0)), 83, jd(926.0)), 84, jd(961.0)), 85, jd(491.0)), 86, jd(930.0)), 87, jd(457.0)), 88, jd(457.0)), 89, jd(644.0)), 90, jd(643.0)), 91, jd(326.0)), 92, jd(186.0)), 93, jd(1219.0)), 94, jd(241.0)), 95, jd(1599.0)), 96, jd(961.0)), 97, jd(302.0)), 98, jd(711.0)), 99, jd(961.0)), 100, jd(961.0)), 101, jd(710.0)), 102, jd(141.0)), 103, jd(1504.0)), 104, jd(1504.0)), 105, jd(1504.0)), 106, jd(1504.0)), 107, jd(1504.0)), 108, jd(1504.0)), 109, jd(1504.0)), 110, jd(1504.0)))
            if (jexc != 0) {
    return 0
    }
        } else {
            TrueTypeFontUtil__uset_widthFloatArray(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(99), 0, jd(1504.0)), 1, jd(967.0)), 2, jd(527.0)), 3, jd(961.0)), 4, jd(957.0)), 5, jd(1087.0)), 6, jd(920.0)), 7, jd(954.0)), 8, jd(973.0)), 9, jd(961.0)), 10, jd(955.0)), 11, jd(1296.0)), 12, jd(1013.0)), 13, jd(1106.0)), 14, jd(1167.0)), 15, jd(815.0)), 16, jd(815.0)), 17, jd(1216.0)), 18, jd(1110.0)), 19, jd(170.0)), 20, jd(520.0)), 21, jd(1056.0)), 22, jd(815.0)), 23, jd(1448.0)), 24, jd(1142.0)), 25, jd(1345.0)), 26, jd(927.0)), 27, jd(1345.0)), 28, jd(1030.0)), 29, jd(920.0)), 30, jd(1096.0)), 31, jd(1119.0)), 32, jd(1219.0)), 33, jd(1841.0)), 34, jd(1166.0)), 35, jd(1147.0)), 36, jd(1005.0)), 37, jd(879.0)), 38, jd(965.0)), 39, jd(792.0)), 40, jd(964.0)), 41, jd(927.0)), 42, jd(753.0)), 43, jd(1034.0)), 44, jd(916.0)), 45, jd(196.0)), 46, jd(469.0)), 47, jd(877.0)), 48, jd(166.0)), 49, jd(1563.0)), 50, jd(916.0)), 51, jd(1007.0)), 52, jd(965.0)), 53, jd(964.0)), 54, jd(631.0)), 55, jd(777.0)), 56, jd(649.0)), 57, jd(917.0)), 58, jd(1026.0)), 59, jd(1548.0)), 60, jd(993.0)), 61, jd(1028.0)), 62, jd(795.0)), 63, jd(241.0)), 64, jd(798.0)), 65, jd(241.0)), 66, jd(905.0)), 67, jd(1477.0)), 68, jd(393.0)), 69, jd(961.0)), 70, jd(555.0)), 71, jd(1029.0)), 72, jd(1010.0)), 73, jd(1378.0)), 74, jd(952.0)), 75, jd(463.0)), 76, jd(463.0)), 77, jd(926.0)), 78, jd(961.0)), 79, jd(491.0)), 80, jd(930.0)), 81, jd(457.0)), 82, jd(457.0)), 83, jd(644.0)), 84, jd(643.0)), 85, jd(326.0)), 86, jd(186.0)), 87, jd(1219.0)), 88, jd(241.0)), 89, jd(1599.0)), 90, jd(961.0)), 91, jd(302.0)), 92, jd(711.0)), 93, jd(961.0)), 94, jd(961.0)), 95, jd(710.0)), 96, jd(141.0)), 97, jd(1504.0)), 98, jd(1504.0)))
            if (jexc != 0) {
    return 0
    }
        }
        var jif_N80005 int64 = 0
    if jt((jb(TrueTypeFontUtil__uget_scale(this) == 2))) {
    jif_N80005 = jd(1.2)
    } else {
    jif_N80005 = jd(1.0)
    }
    TrueTypeFontUtil__uset_widthScale(this, jif_N80005)
    return 0
    return 0
}
func TrueTypeFontUtil__new_0() int64 {
    TrueTypeFontUtil__clinit()
    var this int64 = jnew(jcid_TrueTypeFontUtil, jsize_TrueTypeFontUtil)
    _ = this
    TrueTypeFontUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TrueTypeFontUtil__m_getFontBitmapGL_4__pOSIO(this int64, p_gl int64, p_filename int64, p_cellSize int64, p_basicColor int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_filename int64 = p_filename
    _ = l_filename
    var l_cellSize int64 = p_cellSize
    _ = l_cellSize
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        for {
            if jt(jb(TrueTypeFontUtil__uget_fontImage(this) == OpenGLESImage__sget_NULL_OPENGL_IMAGE())) {
                var l_canvasStrings int64 = CanvasStrings__s_getInstance_0()
                _ = l_canvasStrings
                if (jexc != 0) {
    break
    }
                var l_openGLCapabilities int64 = OpenGLCapabilities__s_getInstance_0()
                _ = l_openGLCapabilities
                if (jexc != 0) {
    break
    }
                if jt(jb(jt(jm_isTextureSizeValid_1__hI(l_openGLCapabilities, 1024)) && jt(jb(TrueTypeFontUtil__uget_scale(this) == 2)))) {
                    var l_FONT_ATLAS_1024 int64 = jr_literal(&jls_3eb0b7c50c37, "/font_1024.png")
                    _ = l_FONT_ATLAS_1024
                    var l_image int64 = Image__s_createImageFromInputStream_1__hU(jm_getResourceAsStream_1__hS(ResourceUtil__s_getInstance_0(), l_FONT_ATLAS_1024))
                    _ = l_image
                    if (jexc != 0) {
    break
    }
                    jm_setName_1__hS(l_image, jgetf_FONT_ATLAS(l_canvasStrings))
                    if (jexc != 0) {
    break
    }
                    TrueTypeFontUtil__uset_fontImage(this, jm_encapsulate_1__hO__xImage(TrueTypeFontUtil__uget_preResourceImageUtil(this), l_image))
                    if (jexc != 0) {
    break
    }
                } else if jt(jm_isTextureSizeValid_1__hI(l_openGLCapabilities, 512)) {
                    var l_FONT_ATLAS_512 int64 = jr_literal(&jls_7537f3ef4d34, "/font_512.png")
                    _ = l_FONT_ATLAS_512
                    var l_image int64 = Image__s_createImageFromInputStream_1__hU(jm_getResourceAsStream_1__hS(ResourceUtil__s_getInstance_0(), l_FONT_ATLAS_512))
                    _ = l_image
                    if (jexc != 0) {
    break
    }
                    jm_setName_1__hS(l_image, jgetf_FONT_ATLAS(l_canvasStrings))
                    if (jexc != 0) {
    break
    }
                    TrueTypeFontUtil__uset_fontImage(this, jm_encapsulate_1__hO__xImage(TrueTypeFontUtil__uget_preResourceImageUtil(this), l_image))
                    if (jexc != 0) {
    break
    }
                } else {
                    var l_FONT_ATLAS_512 int64 = jr_literal(&jls_7537f3ef4d34, "/font_512.png")
                    _ = l_FONT_ATLAS_512
                    var l_image int64 = Image__s_createImageFromInputStream_1__hU(jm_getResourceAsStream_1__hS(ResourceUtil__s_getInstance_0(), l_FONT_ATLAS_512))
                    _ = l_image
                    if (jexc != 0) {
    break
    }
                    jm_setName_1__hS(l_image, jgetf_FONT_ATLAS(l_canvasStrings))
                    if (jexc != 0) {
    break
    }
                    TrueTypeFontUtil__uset_fontImage(this, jm_encapsulate_1__hO__xImage(TrueTypeFontUtil__uget_preResourceImageUtil(this), l_image))
                    if (jexc != 0) {
    break
    }
                }
                return TrueTypeFontUtil__uget_fontImage(this)
            } else {
                return TrueTypeFontUtil__uget_fontImage(this)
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
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jgetf_EXCEPTION(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jthrow(RuntimeException__new_0())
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
func TrueTypeFontUtil__m_saveFontAtlasAsFile_0(this int64) int64 {
        var l_image int64 = jm_getFontBitmap_3__hNUU(this, 0, TrueTypeFontUtil__uget_cellSize(this), jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        var l_imageLoader int64 = ImageLoader__new_0()
        _ = l_imageLoader
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = jm_getWidth_0(l_image)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getHeight_0(l_image)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_pixels int64 = jr_newArray(ji(l_width * l_height))
        _ = l_pixels
        if (jexc != 0) {
    return 0
    }
        jm_getRGB_7__hAIIIIII(l_image, l_pixels, 0, l_width, 0, 0, l_width, l_height)
        if (jexc != 0) {
    return 0
    }
        var l_imageData int64 = ImageData__new_4(l_width, l_height, 32, PaletteData__new_3(16711680, 65280, 255))
        _ = l_imageData
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N81788 bool = true
_ = jfirst_N81788
            for {
                if (!jfirst_N81788) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N81788 = false
                if (!jt(jb(l_index < jr_alen(l_pixels)))) {
                    break
                }
            jr_aset(l_pixels, l_index, (jr_aget(l_pixels, l_index) & 16777215))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        {
            var l_row int64 = 0
        _ = l_row
            var jfirst_N81903 bool = true
_ = jfirst_N81903
            for {
                if (!jfirst_N81903) {
                    l_row = ji(l_row + 1)
                }
                jfirst_N81903 = false
                if (!jt(jb(l_row < l_height))) {
                    break
                }
            jm_setPixels_5__hIIIAI(l_imageData, 0, l_row, l_width, l_pixels, ji(l_row * l_width))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jsetf_transparentPixel(l_imageData, jm_getPixel_2__hII(l_imageData, 0, 0))
        if (jexc != 0) {
    return 0
    }
        jsetf_data(l_imageLoader, jr_aput(jr_newArray(1), 0, l_imageData))
        if (jexc != 0) {
    return 0
    }
        jm_save_2__hSI(l_imageLoader, jr_concat(jgetf_PERIOD(CommonSeps__s_getInstance_0()), jgetf_FONT_ATLAS(CanvasStrings__s_getInstance_0())), SWT__sget_IMAGE_PNG())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TrueTypeFontUtil__m_getFontBitmap_3__pSIO(this int64, p_filename int64, p_cellSize int64, p_basicColor int64) int64 {
    var l_filename int64 = p_filename
    _ = l_filename
    var l_cellSize int64 = p_cellSize
    _ = l_cellSize
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        var l_cellsPerRow2 int64 = ji(TrueTypeFontUtil__uget_CELLS_PER_ROW(this) * 2)
        _ = l_cellsPerRow2
        var l_cellsPerRow3 int64 = ji(TrueTypeFontUtil__uget_CELLS_PER_ROW(this) * 3)
        _ = l_cellsPerRow3
        var l_cellsPerRow4 int64 = ji(TrueTypeFontUtil__uget_CELLS_PER_ROW(this) * 4)
        _ = l_cellsPerRow4
        var l_cellsPerRow5 int64 = ji(TrueTypeFontUtil__uget_CELLS_PER_ROW(this) * 5)
        _ = l_cellsPerRow5
        var l_cellsPerRow6 int64 = ji(TrueTypeFontUtil__uget_CELLS_PER_ROW(this) * 6)
        _ = l_cellsPerRow6
        var l_cellsPerRow7 int64 = ji(TrueTypeFontUtil__uget_CELLS_PER_ROW(this) * 7)
        _ = l_cellsPerRow7
        var l_image int64 = Image__s_createImageWH_2(TrueTypeFontUtil__uget_textureSize(this), TrueTypeFontUtil__uget_textureSize(this))
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        var l_graphics int64 = jm_getGraphics_0(l_image)
        _ = l_graphics
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hI(l_graphics, jm_intValue_0(l_basicColor))
        if (jexc != 0) {
    return 0
    }
        var l_biggestHeight int64 = 0
        _ = l_biggestHeight
        var l_bounds int64 = Rectangle__new_3(jm_createXY_2__hII(PointFactory__s_getInstance_0(), 0, 0), l_cellSize, l_cellSize)
        _ = l_bounds
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = 0
        _ = l_x
        var l_y int64 = 0
        _ = l_y
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N82923 bool = true
_ = jfirst_N82923
            for {
                if (!jfirst_N82923) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N82923 = false
                if (!jt(jb(l_index < TrueTypeFontUtil__uget_size(this)))) {
                    break
                }
            jr_aset(TrueTypeFontUtil__uget_characterArray(this), 0, jm_charAt_1__hI(TrueTypeFontUtil__uget_pattern(this), l_index))
            if (jexc != 0) {
    break
    }
            jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jm_getMaxX_0(l_bounds))
            if (jexc != 0) {
    break
    }
            if jt(jb(ji(jm_getMaxY_0(l_bounds) - jm_getX_0(jm_getPoint_0(l_bounds))) > l_biggestHeight)) {
                l_biggestHeight = ji(jm_getMaxY_0(l_bounds) - jm_getX_0(jm_getPoint_0(l_bounds)))
            if (jexc != 0) {
    break
    }
            }
            l_x = ji((jirem(l_index, TrueTypeFontUtil__uget_CELLS_PER_ROW(this))) * l_cellSize)
            l_x = ji(l_x + (jishr(l_cellSize, 1)))
            l_x = ji(l_x - (jishr(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 1)))
            if (jexc != 0) {
    break
    }
            l_y = ji(0 - (jishr(l_cellSize, 1)))
            if jt(jb(l_index >= TrueTypeFontUtil__uget_CELLS_PER_ROW(this))) {
                l_y = ji(l_y + l_cellSize)
            }
            if jt(jb(l_index >= l_cellsPerRow2)) {
                l_y = ji(l_y + l_cellSize)
            }
            if jt(jb(l_index >= l_cellsPerRow3)) {
                l_y = ji(l_y + l_cellSize)
            }
            if jt(jb(l_index >= l_cellsPerRow4)) {
                l_y = ji(l_y + l_cellSize)
            }
            if jt(jb(l_index >= l_cellsPerRow5)) {
                l_y = ji(l_y + l_cellSize)
            }
            if jt(jb(l_index >= l_cellsPerRow6)) {
                l_y = ji(l_y + l_cellSize)
            }
            if jt(jb(l_index >= l_cellsPerRow7)) {
                l_y = ji(l_y + l_cellSize)
            }
            l_y = ji(l_y + l_cellSize)
            l_y = ji(l_y - (jishr(l_cellSize, 2)))
            jm_drawChar_4__hUIII(l_graphics, jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0), l_x, l_y, 0)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_image
    return 0
    return 0
}
func TrueTypeFontUtil__m_getFontWidths_2__pSI(this int64, p_filename int64, p_fontSize int64) int64 {
    var l_filename int64 = p_filename
    _ = l_filename
    var l_fontSize int64 = p_fontSize
    _ = l_fontSize
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N84071 bool = true
_ = jfirst_N84071
            for {
                if (!jfirst_N84071) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N84071 = false
                if (!jt(jb(l_index < TrueTypeFontUtil__uget_size(this)))) {
                    break
                }
            jr_aset(TrueTypeFontUtil__uget_characterArray(this), 0, jm_charAt_1__hI(TrueTypeFontUtil__uget_pattern(this), l_index))
            if (jexc != 0) {
    break
    }
            if jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) == 32)) {
                jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, (jidiv(l_fontSize, 4)))
                if (jexc != 0) {
    break
    }
            } else {
                var l_shortPatternIndex int64 = jm_indexOf_1__hU(TrueTypeFontUtil__uget_shortPattern(this), jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0))
                _ = l_shortPatternIndex
                if (jexc != 0) {
    break
    }
                var l_w int64 = ji(jr_d2i((jd2f(jd(jf(jr_aget(TrueTypeFontUtil__uget_widthFloatArray(this), l_shortPatternIndex)) / jf(jd(75.0)))))) + 19)
                _ = l_w
                if (jexc != 0) {
    break
    }
                jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, l_w)
                if (jexc != 0) {
    break
    }
                if jt(jb(jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) == 46)) || jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) == 49)))) {
                    jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jladd(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 4))
                if (jexc != 0) {
    break
    }
                }
                if jt(jb(jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) >= 97)) && jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) < 107)))) {
                    jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jlsub(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 2))
                if (jexc != 0) {
    break
    }
                }
                if jt(jb(jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) >= 107)) && jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) < 118)))) {
                    jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jlsub(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 4))
                if (jexc != 0) {
    break
    }
                }
                if jt(jb(jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) >= 118)) && jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) < 122)))) {
                    jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jlsub(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 8))
                if (jexc != 0) {
    break
    }
                }
                if jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) == 68)) {
                    jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jlsub(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 4))
                if (jexc != 0) {
    break
    }
                }
                if jt(jb(jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) >= 65)) && jt(jb(jr_aget(TrueTypeFontUtil__uget_characterArray(this), 0) <= 90)))) {
                    jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, jlsub(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index), 2))
                if (jexc != 0) {
    break
    }
                }
            }
            jr_aset(TrueTypeFontUtil__uget__characterWidth(this), l_index, ji((jd2f(jd(jf(jr_aget(TrueTypeFontUtil__uget__characterWidth(this), l_index)) * jf(TrueTypeFontUtil__uget_widthScale(this)))))))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return TrueTypeFontUtil__uget__characterWidth(this)
    return 0
    return 0
}
var jls_3eb0b7c50c37 int64 = 0
var jls_7537f3ef4d34 int64 = 0


[**VkDisplaySurfaceStereoTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html) — 3D Stereo type

Possible values of [VkDisplaySurfaceStereoCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoCreateInfoNV.html)::`stereoType`, specifying the type of 3D stereo presentation the display will be configured for, are:

```c
// Provided by VK_NV_display_stereo
typedef enum VkDisplaySurfaceStereoTypeNV {
    VK_DISPLAY_SURFACE_STEREO_TYPE_NONE_NV = 0,
    VK_DISPLAY_SURFACE_STEREO_TYPE_ONBOARD_DIN_NV = 1,
    VK_DISPLAY_SURFACE_STEREO_TYPE_HDMI_3D_NV = 2,
    VK_DISPLAY_SURFACE_STEREO_TYPE_INBAND_DISPLAYPORT_NV = 3,
} VkDisplaySurfaceStereoTypeNV;
```

## Description

- [VK\_DISPLAY\_SURFACE\_STEREO\_TYPE\_NONE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html) specifies no configuration for stereo presentation. This is the default behavior if [VkDisplaySurfaceStereoCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoCreateInfoNV.html) is not provided.
- [VK\_DISPLAY\_SURFACE\_STEREO\_TYPE\_ONBOARD\_DIN\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html) specifies configuration for glasses that connect via a DIN connector on the back of the graphics card.
- [VK\_DISPLAY\_SURFACE\_STEREO\_TYPE\_HDMI\_3D\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html) specifies configuration for HDMI 3D compatible display devices with their own stereo emitters. This is also known as HDMI Frame Packed Stereo, where the left and right eye images are stacked into a single frame with a doubled pixel clock and refresh rate.
- [VK\_DISPLAY\_SURFACE\_STEREO\_TYPE\_INBAND\_DISPLAYPORT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html) specifies configuration for DisplayPort display devices with in-band stereo signaling and emitters.

## See Also

[VK\_NV\_display\_stereo](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_display_stereo.html), [VkDisplaySurfaceStereoCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoCreateInfoNV.html)

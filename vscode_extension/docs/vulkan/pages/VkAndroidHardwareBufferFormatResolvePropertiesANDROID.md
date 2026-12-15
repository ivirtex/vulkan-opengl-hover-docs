[**VkAndroidHardwareBufferFormatResolvePropertiesANDROID**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatResolvePropertiesANDROID.html) — Structure defining properties of resolves using an external format

The [VkAndroidHardwareBufferFormatResolvePropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatResolvePropertiesANDROID.html) structure is defined as:

```c
// Provided by VK_ANDROID_external_format_resolve
typedef struct VkAndroidHardwareBufferFormatResolvePropertiesANDROID {
    VkStructureType sType;
    void* pNext;
    VkFormat colorAttachmentFormat;
} VkAndroidHardwareBufferFormatResolvePropertiesANDROID;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `colorAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) specifying the format of color attachment images that **must** be used for color attachments when resolving to the specified external format. If the implementation supports external format resolves for the specified external format, this value will be a color format supporting the [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) in [VkFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties.html)::`optimalTilingFeatures` as returned by [vkGetPhysicalDeviceFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties.html) with `format` equal to `colorAttachmentFormat`. If external format resolves are not supported, this value will be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html).

## Description

Any Android hardware buffer created with the `GRALLOC_USAGE_HW_RENDER` flag **must** be renderable in some way in Vulkan, either:

- [VkAndroidHardwareBufferFormatPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatPropertiesANDROID.html)::`format` **must** be a format that supports [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) or [VK\_FORMAT\_FEATURE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) in [VkFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties.html)::`optimalTilingFeatures`; or
- `colorAttachmentFormat` **must** be a format that supports [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) in [VkFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties.html)::`optimalTilingFeatures`.

## See Also

[VK\_ANDROID\_external\_format\_resolve](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ANDROID_external_format_resolve.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

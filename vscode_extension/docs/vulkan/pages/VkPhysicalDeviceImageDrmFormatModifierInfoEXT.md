[**VkPhysicalDeviceImageDrmFormatModifierInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html) — Structure specifying a DRM format modifier as image creation parameter

To query the image capabilities that are compatible with a [Linux DRM format modifier](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-drm-format-modifier), set [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html)::`tiling` to [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) and add a [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html) structure to the `pNext` chain of [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html).

The [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html) structure is defined as:

```c
// Provided by VK_EXT_image_drm_format_modifier
typedef struct VkPhysicalDeviceImageDrmFormatModifierInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint64_t drmFormatModifier;
    VkSharingMode sharingMode;
    uint32_t queueFamilyIndexCount;
    const uint32_t* pQueueFamilyIndices;
} VkPhysicalDeviceImageDrmFormatModifierInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `drmFormatModifier` is the image’s *Linux DRM format modifier*, corresponding to [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html)::`drmFormatModifier` or to [VkImageDrmFormatModifierListCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierListCreateInfoEXT.html)::`pDrmFormatModifiers`.
- `sharingMode` specifies how the image will be accessed by multiple queue families.
- `queueFamilyIndexCount` is the number of entries in the `pQueueFamilyIndices` array.
- `pQueueFamilyIndices` is a pointer to an array of queue families that will access the image. It is ignored if `sharingMode` is not [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html).

## Description

If the `drmFormatModifier` is incompatible with the parameters specified in [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) and its `pNext` chain, then [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) returns [VK\_ERROR\_FORMAT\_NOT\_SUPPORTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). The implementation **must** support the query of any `drmFormatModifier`, including unknown and invalid modifier values.

### Valid Usage

- If `sharingMode` is [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), then `pQueueFamilyIndices` **must** be a valid pointer to an array of `queueFamilyIndexCount` `uint32_t` values
- If the [`maintenance11`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance11) feature is supported and `sharingMode` is [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), then `queueFamilyIndexCount` **must** be greater than `0`
- If the [`maintenance11`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance11) feature is not supported and `sharingMode` is [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), then `queueFamilyIndexCount` **must** be greater than `1`
- If `sharingMode` is [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), each element of `pQueueFamilyIndices` **must** be unique and **must** be less than the `pQueueFamilyPropertyCount` returned by [vkGetPhysicalDeviceQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyProperties2.html) for the `physicalDevice` that was used to create `device`

## See Also

[VK\_EXT\_image\_drm\_format\_modifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_drm_format_modifier.html), [VkSharingMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

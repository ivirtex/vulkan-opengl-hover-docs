[**VkExternalImageFormatPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatPropertiesNV.html) — Structure specifying external image format properties

The `VkExternalImageFormatPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_external_memory_capabilities
typedef struct VkExternalImageFormatPropertiesNV {
    VkImageFormatProperties imageFormatProperties;
    VkExternalMemoryFeatureFlagsNV externalMemoryFeatures;
    VkExternalMemoryHandleTypeFlagsNV exportFromImportedHandleTypes;
    VkExternalMemoryHandleTypeFlagsNV compatibleHandleTypes;
} VkExternalImageFormatPropertiesNV;
```

## Members

- `imageFormatProperties` will be filled in as when calling [vkGetPhysicalDeviceImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties.html), but the values returned **may** vary depending on the external handle type requested.
- `externalMemoryFeatures` is a bitmask of [VkExternalMemoryFeatureFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsNV.html), indicating properties of the external memory handle type ([vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)::`externalHandleType`) being queried, or 0 if the external memory handle type is 0.
- `exportFromImportedHandleTypes` is a bitmask of [VkExternalMemoryHandleTypeFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) containing a bit set for every external handle type that **may** be used to create memory from which the handles of the type specified in [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)::`externalHandleType` **can** be exported, or 0 if the external memory handle type is 0.
- `compatibleHandleTypes` is a bitmask of [VkExternalMemoryHandleTypeFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) containing a bit set for every external handle type that **may** be specified simultaneously with the handle type specified by [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)::`externalHandleType` when calling [vkAllocateMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateMemory.html), or 0 if the external memory handle type is 0. `compatibleHandleTypes` will always contain [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)::`externalHandleType`.

## See Also

[VK\_NV\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory_capabilities.html), [VkExternalMemoryFeatureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagsNV.html), [VkExternalMemoryHandleTypeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagsNV.html), [VkImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties.html), [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)

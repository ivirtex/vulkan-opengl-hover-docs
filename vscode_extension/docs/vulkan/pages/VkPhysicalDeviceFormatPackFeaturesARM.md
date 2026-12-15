[**VkPhysicalDeviceFormatPackFeaturesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFormatPackFeaturesARM.html) — Structure describing whether the additional formats feature is supported by an implementation

The `VkPhysicalDeviceFormatPackFeaturesARM` structure is defined as:

```c
// Provided by VK_ARM_format_pack
typedef struct VkPhysicalDeviceFormatPackFeaturesARM {
    VkStructureType sType;
    void* pNext;
    VkBool32 formatPack;
} VkPhysicalDeviceFormatPackFeaturesARM;
```

## Members

This structure describes the following feature:

- `formatPack` indicates that the implementation **must** support using a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of [VK\_FORMAT\_R10X6\_UINT\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R10X6G10X6\_UINT\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R10X6G10X6B10X6A10X6\_UINT\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R12X4\_UINT\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R12X4G12X4\_UINT\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R12X4G12X4B12X4A12X4\_UINT\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R14X2\_UINT\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R14X2G14X2\_UINT\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), and [VK\_FORMAT\_R14X2G14X2B14X2A14X2\_UINT\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), with at least the following [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)

## Description

If the `VkPhysicalDeviceFormatPackFeaturesARM` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceFormatPackFeaturesARM`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_ARM\_format\_pack](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_format_pack.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

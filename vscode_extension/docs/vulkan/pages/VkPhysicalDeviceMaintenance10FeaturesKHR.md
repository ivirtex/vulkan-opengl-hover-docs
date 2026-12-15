[**VkPhysicalDeviceMaintenance10FeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance10FeaturesKHR.html) — Structure describing whether the implementation supports maintenance10 functionality

The `VkPhysicalDeviceMaintenance10FeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance10
typedef struct VkPhysicalDeviceMaintenance10FeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 maintenance10;
} VkPhysicalDeviceMaintenance10FeaturesKHR;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maintenance10` indicates that the implementation supports the following:

  - New image format feature bits that indicate support for copying depth or stencil aspects using non-graphics queue families
  - If [vkCmdSetSampleMaskEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetSampleMaskEXT.html) is called with `pSampleMask` set to `NULL`, it is treated as if the mask has all bits set to `1`.
  - Add [vkCmdEndRendering2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2KHR.html) as an extensible version of [vkCmdEndRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering.html)
  - Add input attachment information to dynamic rendering
  - Require that vertex inputs follow sRGB encoding when those formats are used, instead of being underspecified.
  - Add a query to determine if sRGB images are resolved in nonlinear or linear space by default
  - Add an optional feature to allow applications to override the default sRGB resolve behavior
  - Add resolve mode and depth-stencil resolve support to [vkCmdResolveImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2.html) to bring it in-line with render pass attachment resolves

## Description

If the `VkPhysicalDeviceMaintenance10FeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceMaintenance10FeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

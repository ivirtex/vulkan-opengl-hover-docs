[**VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT.html) — Structure describing advanced blending features that can be supported by an implementation

The `VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_blend_operation_advanced
typedef struct VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 advancedBlendCoherentOperations;
} VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `advancedBlendCoherentOperations` specifies whether blending using [advanced blend operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blend-advanced) is guaranteed to execute atomically and in [primitive order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-primitive-order). If this is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_NONCOHERENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) is treated the same as [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), and advanced blending needs no additional synchronization over basic blending. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then memory dependencies are required to guarantee order between two advanced blending operations that occur on the same sample.

## Description

If the `VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_blend\_operation\_advanced](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

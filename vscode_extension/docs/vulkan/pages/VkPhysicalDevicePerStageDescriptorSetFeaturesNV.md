[**VkPhysicalDevicePerStageDescriptorSetFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerStageDescriptorSetFeaturesNV.html) — Structure describing feature to allow descriptor set layout bindings to be per-stage

The `VkPhysicalDevicePerStageDescriptorSetFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_per_stage_descriptor_set
typedef struct VkPhysicalDevicePerStageDescriptorSetFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 perStageDescriptorSet;
    VkBool32 dynamicPipelineLayout;
} VkPhysicalDevicePerStageDescriptorSetFeaturesNV;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `perStageDescriptorSet` indicates that the implementation allows the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PER\_STAGE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) descriptor set layout creation flag to be used so the bindings are specified per-stage rather than across all stages.
- `dynamicPipelineLayout` indicates the implementation allows the `layout` member of [VkBindDescriptorSetsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDescriptorSetsInfo.html), [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html), [VkPushDescriptorSetInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetInfo.html), [VkPushDescriptorSetWithTemplateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetWithTemplateInfo.html), [VkSetDescriptorBufferOffsetsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetDescriptorBufferOffsetsInfoEXT.html) and [VkBindDescriptorBufferEmbeddedSamplersInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDescriptorBufferEmbeddedSamplersInfoEXT.html) to be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) and [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) **can** be chained off those structures' `pNext` instead.

## Description

If the `VkPhysicalDevicePerStageDescriptorSetFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDevicePerStageDescriptorSetFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_per\_stage\_descriptor\_set](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_per_stage_descriptor_set.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

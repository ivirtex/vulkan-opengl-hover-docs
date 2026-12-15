[**VkPhysicalDeviceTensorPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTensorPropertiesARM.html) — Structure describing the tensor properties of a physical device

The `VkPhysicalDeviceTensorPropertiesARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkPhysicalDeviceTensorPropertiesARM {
    VkStructureType sType;
    void* pNext;
    uint32_t maxTensorDimensionCount;
    uint64_t maxTensorElements;
    uint64_t maxPerDimensionTensorElements;
    int64_t maxTensorStride;
    uint64_t maxTensorSize;
    uint32_t maxTensorShaderAccessArrayLength;
    uint32_t maxTensorShaderAccessSize;
    uint32_t maxDescriptorSetStorageTensors;
    uint32_t maxPerStageDescriptorSetStorageTensors;
    uint32_t maxDescriptorSetUpdateAfterBindStorageTensors;
    uint32_t maxPerStageDescriptorUpdateAfterBindStorageTensors;
    VkBool32 shaderStorageTensorArrayNonUniformIndexingNative;
    VkShaderStageFlags shaderTensorSupportedStages;
} VkPhysicalDeviceTensorPropertiesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxTensorDimensionCount` is the maximum number of dimensions that can be specified in the `dimensionCount` member of [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html).
- `maxTensorElements` is the maximum number of data elements in a created tensor as specified in the [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) of [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html). The number of data elements in a tensor is computed as the product of `pDimensions`\[i] for all 0 ≤ i ≤ dimensionCount-1.
- `maxPerDimensionTensorElements` is the maximum number of data elements alongside any dimension of a tensor.
- `maxTensorStride` is the maximum value for a tensor stride that can be used in [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pStrides`.
- `maxTensorSize` is the maximum size, in bytes, of a tensor.
- `maxTensorShaderAccessArrayLength` is the maximum number of elements in an array returned by `OpTensorReadARM` or consumed by `OpTensorWriteARM`.
- `maxTensorShaderAccessSize` is the maximum size in bytes of the data that can be read from a tensor with `OpTensorReadARM` or written to a tensor with `OpTensorWriteARM`.
- `maxDescriptorSetStorageTensors` is the maximum number of tensors that **can** be included in descriptor bindings in a pipeline layout across all pipeline shader stages and descriptor set numbers. Descriptors with a type of [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) count against this limit.
- `maxPerStageDescriptorSetStorageTensors` is the maximum number of tensors that **can** be accessible to a single shader stage in a pipeline layout. Descriptors with a type of [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) count against this limit. A descriptor is accessible to a pipeline shader stage when the `stageFlags` member of the [VkDescriptorSetLayoutBinding](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBinding.html) structure has the bit for that shader stage set.
- `maxDescriptorSetUpdateAfterBindStorageTensors` is similar to `maxDescriptorSetStorageTensors` but counts descriptors from descriptor sets created with or without the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_UPDATE\_AFTER\_BIND\_POOL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) bit set.
- `maxPerStageDescriptorUpdateAfterBindStorageTensors` is similar to `maxPerStageDescriptorSetStorageTensors` but counts descriptors from descriptor sets created with or without the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_UPDATE\_AFTER\_BIND\_POOL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) bit set.
- `shaderStorageTensorArrayNonUniformIndexingNative` is a boolean value indicating whether storage tensor descriptors natively support nonuniform indexing. If this is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then a single dynamic instance of an instruction that nonuniformly indexes an array of storage tensors may execute multiple times in order to access all the descriptors.
- `shaderTensorSupportedStages` is a bitfield of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) describing the shader stages that **can** access tensor resources. `shaderTensorSupportedStages` will have the [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) bit set if any of the physical device’s queues support [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).

## Description

If the `VkPhysicalDeviceTensorPropertiesARM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

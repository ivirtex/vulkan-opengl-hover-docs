[**VkDescriptorType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) — Specifies the type of a descriptor in a descriptor set

Possible descriptor types are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkDescriptorType {
    VK_DESCRIPTOR_TYPE_SAMPLER = 0,
    VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER = 1,
    VK_DESCRIPTOR_TYPE_SAMPLED_IMAGE = 2,
    VK_DESCRIPTOR_TYPE_STORAGE_IMAGE = 3,
    VK_DESCRIPTOR_TYPE_UNIFORM_TEXEL_BUFFER = 4,
    VK_DESCRIPTOR_TYPE_STORAGE_TEXEL_BUFFER = 5,
    VK_DESCRIPTOR_TYPE_UNIFORM_BUFFER = 6,
    VK_DESCRIPTOR_TYPE_STORAGE_BUFFER = 7,
    VK_DESCRIPTOR_TYPE_UNIFORM_BUFFER_DYNAMIC = 8,
    VK_DESCRIPTOR_TYPE_STORAGE_BUFFER_DYNAMIC = 9,
    VK_DESCRIPTOR_TYPE_INPUT_ATTACHMENT = 10,
  // Provided by VK_VERSION_1_3
    VK_DESCRIPTOR_TYPE_INLINE_UNIFORM_BLOCK = 1000138000,
  // Provided by VK_KHR_acceleration_structure
    VK_DESCRIPTOR_TYPE_ACCELERATION_STRUCTURE_KHR = 1000150000,
  // Provided by VK_NV_ray_tracing
    VK_DESCRIPTOR_TYPE_ACCELERATION_STRUCTURE_NV = 1000165000,
  // Provided by VK_QCOM_image_processing
    VK_DESCRIPTOR_TYPE_SAMPLE_WEIGHT_IMAGE_QCOM = 1000440000,
  // Provided by VK_QCOM_image_processing
    VK_DESCRIPTOR_TYPE_BLOCK_MATCH_IMAGE_QCOM = 1000440001,
  // Provided by VK_ARM_tensors
    VK_DESCRIPTOR_TYPE_TENSOR_ARM = 1000460000,
  // Provided by VK_EXT_mutable_descriptor_type
    VK_DESCRIPTOR_TYPE_MUTABLE_EXT = 1000351000,
  // Provided by VK_NV_partitioned_acceleration_structure
    VK_DESCRIPTOR_TYPE_PARTITIONED_ACCELERATION_STRUCTURE_NV = 1000570000,
  // Provided by VK_EXT_inline_uniform_block
    VK_DESCRIPTOR_TYPE_INLINE_UNIFORM_BLOCK_EXT = VK_DESCRIPTOR_TYPE_INLINE_UNIFORM_BLOCK,
  // Provided by VK_VALVE_mutable_descriptor_type
    VK_DESCRIPTOR_TYPE_MUTABLE_VALVE = VK_DESCRIPTOR_TYPE_MUTABLE_EXT,
} VkDescriptorType;
```

## Description

- [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [sampler descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-sampler).
- [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [combined image sampler descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-combinedimagesampler).
- [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [sampled image descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-sampledimage).
- [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [storage image descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storageimage).
- [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [uniform texel buffer descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-uniformtexelbuffer).
- [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [storage texel buffer descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagetexelbuffer).
- [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [uniform buffer descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-uniformbuffer).
- [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [storage buffer descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagebuffer).
- [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [dynamic uniform buffer descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-uniformbufferdynamic).
- [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [dynamic storage buffer descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagebufferdynamic).
- [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies an [input attachment descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-inputattachment).
- [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies an [inline uniform block](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-inlineuniformblock).
- [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies an [acceleration structure descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-accelerationstructure).
- [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies an [acceleration structure descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-accelerationstructure).
- [VK\_DESCRIPTOR\_TYPE\_MUTABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [descriptor of mutable type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-mutable).
- [VK\_DESCRIPTOR\_TYPE\_PARTITIONED\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [partitioned acceleration structure descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-partitionedaccelerationstructure).
- [VK\_DESCRIPTOR\_TYPE\_SAMPLE\_WEIGHT\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [sampled weight image descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-weightimage).
- [VK\_DESCRIPTOR\_TYPE\_BLOCK\_MATCH\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [block matching image descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-blockmatch).
- [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifies a [storage tensor descriptor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagetensor).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorGetInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetInfoEXT.html), [VkDescriptorPoolSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolSize.html), [VkDescriptorSetLayoutBinding](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBinding.html), [VkDescriptorUpdateTemplateEntry](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateEntry.html), [VkImageViewHandleInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewHandleInfoNVX.html), [VkMutableDescriptorTypeListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMutableDescriptorTypeListEXT.html), [VkResourceDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html), [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html), [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html)

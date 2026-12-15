[**VkTensorViewCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html) — Structure specifying parameters of a newly created tensor view

The `VkTensorViewCreateInfoARM` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap, VK_ARM_tensors
typedef struct VkTensorViewCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkTensorViewCreateFlagsARM flags;
    VkTensorARM tensor;
    VkFormat format;
} VkTensorViewCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `tensor` is a [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html) on which the view will be created.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) describing the format and type used to interpret elements in the tensor.

## Description

If `tensor` was created with the [VK\_TENSOR\_CREATE\_MUTABLE\_FORMAT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html) flag, `format` **can** be different from the tensor’s format, but if they are not equal they **must** be *compatible*. Tensor format compatibility is defined in the [Format Compatibility Classes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility-classes) section. Views of compatible formats will have the same mapping between element locations irrespective of the `format`, with only the interpretation of the bit pattern changing.

> Values intended to be used with one view format **may** not be exactly preserved when written or read through a different format. For example, an integer value that happens to have the bit pattern of a floating-point denorm or NaN **may** be flushed or canonicalized when written or read through a view with a floating-point format. Similarly, a value written through a signed normalized format that has a bit pattern exactly equal to -2b **may** be changed to -2b + 1 as described in [Conversion from Normalized Fixed-Point to Floating-Point](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-fixedfpconv).

### Valid Usage

- If `tensor` was not created with [VK\_TENSOR\_CREATE\_MUTABLE\_FORMAT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html) flag, `format` **must** be identical to the `format` used to create `tensor`
- If `tensor` was created with [VK\_TENSOR\_CREATE\_MUTABLE\_FORMAT\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html) flag, `format` **must** be compatible with the `format` used to create `tensor`, as defined in [Format Compatibility Classes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility-classes)
- If `flags` includes [VK\_TENSOR\_VIEW\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagBitsARM.html), the [`descriptorBufferCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorBufferCaptureReplay) feature **must** be enabled
- If the `pNext` chain includes a [VkOpaqueCaptureDescriptorDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDescriptorDataCreateInfoEXT.html) structure, `flags` **must** contain [VK\_TENSOR\_VIEW\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagBitsARM.html)
- The `usage` flags of `tensor` **must** have at least one of the following bits set:

  - [VK\_TENSOR\_USAGE\_SHADER\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html)
  - [VK\_TENSOR\_USAGE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html)
- The tensor view’s [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-tensor-view-format-features) **must** contain the format feature flags required by the `usage` flags of `tensor` for `format` as indicated in the [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#format-feature-dependent-usage-flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#format-feature-dependent-usage-flags) section
- If `tensor` is non-sparse then it **must** be bound completely and contiguously to a single [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkResourceDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorDataEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html), [VkTensorViewCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagsARM.html), [vkCreateTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorViewARM.html)

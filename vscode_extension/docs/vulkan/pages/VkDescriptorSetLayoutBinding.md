[**VkDescriptorSetLayoutBinding**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBinding.html) — Structure specifying a descriptor set layout binding

The `VkDescriptorSetLayoutBinding` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDescriptorSetLayoutBinding {
    uint32_t binding;
    VkDescriptorType descriptorType;
    uint32_t descriptorCount;
    VkShaderStageFlags stageFlags;
    const VkSampler* pImmutableSamplers;
} VkDescriptorSetLayoutBinding;
```

## Members

- `binding` is the binding number of this entry and corresponds to a resource of the same binding number in the shader stages.
- `descriptorType` is a [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifying which type of resource descriptors are used for this binding.
- `descriptorCount` is the number of descriptors contained in the binding, accessed in a shader as an array, except if `descriptorType` is [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) in which case `descriptorCount` is the size in bytes of the inline uniform block. If `descriptorCount` is zero this binding entry is reserved and the resource **must** not be accessed from any stage via this binding within any pipeline using the set layout.
- `stageFlags` member is a bitmask of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifying which pipeline shader stages **can** access a resource for this binding. [VK\_SHADER\_STAGE\_ALL](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) is a shorthand specifying that all defined shader stages, including any additional stages defined by extensions, **can** access the resource.

  If a shader stage is not included in `stageFlags`, then a resource **must** not be accessed from that stage via this binding within any pipeline using the set layout. Other than input attachments which are limited to the fragment shader, there are no limitations on what combinations of stages **can** use a descriptor binding, and in particular a binding **can** be used by both graphics stages and the compute stage.
- `pImmutableSamplers` affects initialization of samplers. If `descriptorType` specifies a [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) type descriptor, then `pImmutableSamplers` **can** be used to initialize a set of *immutable samplers*. Immutable samplers are permanently bound into the set layout and **must** not be changed; updating a [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor with immutable samplers is not allowed and updates to a [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor with immutable samplers do not modify the samplers (the image views are updated, but the sampler updates are ignored). If `pImmutableSamplers` is not `NULL`, then it is a pointer to an array of sampler handles that will be copied into the set layout and used for the corresponding binding. Only the sampler handles are copied; the sampler objects **must** not be destroyed before the final use of the set layout and any descriptor pools and sets created using it. If `pImmutableSamplers` is `NULL`, then the sampler slots are dynamic and sampler handles **must** be bound into descriptor sets using this layout. If `descriptorType` is not one of these descriptor types, then `pImmutableSamplers` is ignored.

## Description

The above layout definition allows the descriptor bindings to be specified sparsely such that not all binding numbers between 0 and the maximum binding number need to be specified in the `pBindings` array. Bindings that are not specified have a `descriptorCount` and `stageFlags` of zero. However, all binding numbers between 0 and the maximum binding number in the [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html)::`pBindings` array **may** consume memory in the descriptor set layout even if not all descriptor bindings are used, though it **should** not consume additional memory from the descriptor pool.

> The maximum binding number specified **should** be as compact as possible to avoid wasted memory.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBinding.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html)

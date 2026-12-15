[**VkDescriptorSetAllocateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAllocateInfo.html) — Structure specifying the allocation parameters for descriptor sets

The `VkDescriptorSetAllocateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDescriptorSetAllocateInfo {
    VkStructureType sType;
    const void* pNext;
    VkDescriptorPool descriptorPool;
    uint32_t descriptorSetCount;
    const VkDescriptorSetLayout* pSetLayouts;
} VkDescriptorSetAllocateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `descriptorPool` is the pool which the sets will be allocated from.
- `descriptorSetCount` determines the number of descriptor sets to be allocated from the pool.
- `pSetLayouts` is a pointer to an array of descriptor set layouts, with each member specifying how the corresponding descriptor set is allocated.

### Valid Usage

- If the [VK\_KHR\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance1.html) extension is not enabled and [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)::`apiVersion` is less than Vulkan 1.1, `descriptorSetCount` **must** not be greater than the number of sets that are currently available for allocation in `descriptorPool`
- If the [VK\_KHR\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance1.html) extension is not enabled and [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)::`apiVersion` is less than Vulkan 1.1, `descriptorPool` **must** have enough free descriptor capacity remaining to allocate the descriptor sets of the specified layouts
- Each element of `pSetLayouts` **must** not have been created with [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PUSH\_DESCRIPTOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) set
- If any element of `pSetLayouts` was created with the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_UPDATE\_AFTER\_BIND\_POOL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) bit set, `descriptorPool` **must** have been created with the [VK\_DESCRIPTOR\_POOL\_CREATE\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) flag set
- If `pSetLayouts`\[i] was created with an element of `pBindingFlags` that includes [VK\_DESCRIPTOR\_BINDING\_VARIABLE\_DESCRIPTOR\_COUNT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBitsEXT.html), and [VkDescriptorSetVariableDescriptorCountAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetVariableDescriptorCountAllocateInfo.html) is included in the `pNext` chain, and `VkDescriptorSetVariableDescriptorCountAllocateInfo`::`descriptorSetCount` is not zero, then [VkDescriptorSetVariableDescriptorCountAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetVariableDescriptorCountAllocateInfo.html)::`pDescriptorCounts`\[i] **must** be less than or equal to [VkDescriptorSetLayoutBinding](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBinding.html)::`descriptorCount` for the corresponding binding used to create `pSetLayouts`\[i]
- If any element of `pSetLayouts` was created with the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_HOST\_ONLY\_POOL\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) bit set, `descriptorPool` **must** have been created with the [VK\_DESCRIPTOR\_POOL\_CREATE\_HOST\_ONLY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html) flag set
- Each element of `pSetLayouts` **must** not have been created with the [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html) bit set

### Host Synchronization

- Host access to `descriptorPool` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPool.html), [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkAllocateDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateDescriptorSets.html)

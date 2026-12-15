[**VkPrivateDataSlotCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateInfo.html) — Structure specifying the parameters of private data slot construction

The `VkPrivateDataSlotCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkPrivateDataSlotCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPrivateDataSlotCreateFlags flags;
} VkPrivateDataSlotCreateInfo;
```

```c
// Provided by VK_EXT_private_data
// Equivalent to VkPrivateDataSlotCreateInfo
typedef VkPrivateDataSlotCreateInfo VkPrivateDataSlotCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPrivateDataSlotCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBits.html) specifying additional parameters of the private data slot.

### Valid Usage

- If `flags` contains [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html), the [`privateDataBaseHandle`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-privateDataBaseHandle) feature **must** be enabled

## See Also

[VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkPrivateDataSlotCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreatePrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePrivateDataSlot.html), [vkCreatePrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePrivateDataSlot.html)

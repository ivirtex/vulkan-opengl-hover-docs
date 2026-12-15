[**VkSparseImageOpaqueMemoryBindInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageOpaqueMemoryBindInfo.html) — Structure specifying sparse image opaque memory bind information

Memory is bound to opaque regions of `VkImage` objects created with the [VK\_IMAGE\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) flag using the following structure:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseImageOpaqueMemoryBindInfo {
    VkImage image;
    uint32_t bindCount;
    const VkSparseMemoryBind* pBinds;
} VkSparseImageOpaqueMemoryBindInfo;
```

## Members

- `image` is the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object to be bound.
- `bindCount` is the number of [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html) structures in the `pBinds` array.
- `pBinds` is a pointer to an array of [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html) structures.

## Description

> This structure is normally used to bind memory to fully-resident sparse images or for mip tail regions of partially resident images. However, it **can** also be used to bind memory for the entire binding range of partially resident images.
>
> If the `pBinds`\[i].flags of an element *i* of `pBinds` does not contain [VK\_SPARSE\_MEMORY\_BIND\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html), the `resourceOffset` is in the range \[0, [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html)::`size`). This range includes data from all aspects of the image, including metadata. For most implementations this will probably mean that the `resourceOffset` is a simple device address offset within the resource. It is possible for an application to bind a range of memory that includes both resource data and metadata. However, the application would not know what part of the image the memory is used for, or if any range is being used for metadata.
>
> If the `pBinds`\[i].flags of an element *i* of `pBinds` contains [VK\_SPARSE\_MEMORY\_BIND\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html), the binding range specified **must** be within the mip tail region of the metadata aspect. In this case the `resourceOffset` is not **required** to be a simple device address offset within the resource. However, it *is* defined to be within \[`imageMipTailOffset`, `imageMipTailOffset` + `imageMipTailSize`) for the metadata aspect. See [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html) for the full constraints on binding region with this flag present.

### Valid Usage

- If the `flags` member of any element of `pBinds` contains [VK\_SPARSE\_MEMORY\_BIND\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html), the binding range defined **must** be within the mip tail region of the metadata aspect of `image`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkSparseMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html)

[**VkSparseImageMemoryBindInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBindInfo.html) — Structure specifying sparse image memory bind information

Memory **can** be bound to sparse image blocks of `VkImage` objects created with the [VK\_IMAGE\_CREATE\_SPARSE\_RESIDENCY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) flag using the following structure:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseImageMemoryBindInfo {
    VkImage image;
    uint32_t bindCount;
    const VkSparseImageMemoryBind* pBinds;
} VkSparseImageMemoryBindInfo;
```

## Members

- `image` is the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object to be bound.
- `bindCount` is the number of [VkSparseImageMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBind.html) structures in the `pBinds` array.
- `pBinds` is a pointer to an array of [VkSparseImageMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBind.html) structures.

### Valid Usage

- The `subresource.mipLevel` member of each element of `pBinds` **must** be less than the `mipLevels` specified in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) when `image` was created
- The `subresource.arrayLayer` member of each element of `pBinds` **must** be less than the `arrayLayers` specified in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) when `image` was created
- The `subresource.aspectMask` member of each element of `pBinds` **must** be valid for the `format` specified in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) when `image` was created
- `image` **must** have been created with [VK\_IMAGE\_CREATE\_SPARSE\_RESIDENCY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkSparseImageMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBind.html)

[**vkGetImageSparseMemoryRequirements**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements.html) — Query the memory requirements for a sparse image

To query sparse memory requirements for an image, call:

```c
// Provided by VK_VERSION_1_0
void vkGetImageSparseMemoryRequirements(
    VkDevice device,
    VkImage image,
    uint32_t* pSparseMemoryRequirementCount,
    VkSparseImageMemoryRequirements* pSparseMemoryRequirements);
```

## Parameters

- `device` is the logical device that owns the image.
- `image` is the [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) object to get the memory requirements for.
- `pSparseMemoryRequirementCount` is a pointer to an integer related to the number of sparse memory requirements available or queried, as described below.
- `pSparseMemoryRequirements` is either `NULL` or a pointer to an array of `VkSparseImageMemoryRequirements` structures.

## Description

If `pSparseMemoryRequirements` is `NULL`, then the number of sparse memory requirements available is returned in `pSparseMemoryRequirementCount`. Otherwise, `pSparseMemoryRequirementCount` **must** point to a variable set by the application to the number of elements in the `pSparseMemoryRequirements` array, and on return the variable is overwritten with the number of structures actually written to `pSparseMemoryRequirements`. If `pSparseMemoryRequirementCount` is less than the number of sparse memory requirements available, at most `pSparseMemoryRequirementCount` structures will be written.

If the image was not created with [VK\_IMAGE\_CREATE\_SPARSE\_RESIDENCY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) then `pSparseMemoryRequirementCount` will be zero and `pSparseMemoryRequirements` will not be written to.

> It is legal for an implementation to report a larger value in `VkMemoryRequirements`::`size` than would be obtained by adding together memory sizes for all `VkSparseImageMemoryRequirements` returned by `vkGetImageSparseMemoryRequirements`. This **may** occur when the implementation requires unused padding in the address range describing the resource.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkSparseImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html)

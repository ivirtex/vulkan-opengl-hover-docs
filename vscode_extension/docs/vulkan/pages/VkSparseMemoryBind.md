[**VkSparseMemoryBind**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html) — Structure specifying a sparse memory bind operation

The `VkSparseMemoryBind` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseMemoryBind {
    VkDeviceSize resourceOffset;
    VkDeviceSize size;
    VkDeviceMemory memory;
    VkDeviceSize memoryOffset;
    VkSparseMemoryBindFlags flags;
} VkSparseMemoryBind;
```

## Members

- `resourceOffset` is the offset into the resource.
- `size` is the size of the memory region to be bound.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object that the range of the resource is bound to. If `memory` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the range is unbound.
- `memoryOffset` is the offset into the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object to bind the resource range to. If `memory` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), this value is ignored.
- `flags` is a bitmask of [VkSparseMemoryBindFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html) specifying usage of the binding operation.

## Description

The *binding range* \[`resourceOffset`, `resourceOffset` + `size`) has different constraints based on `flags`. If `flags` contains [VK\_SPARSE\_MEMORY\_BIND\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html), the binding range **must** be within the mip tail region of the metadata aspect. This metadata region is defined by:

metadataRegion = [base, base + `imageMipTailSize`)

base = `imageMipTailOffset` + `imageMipTailStride` × n

and `imageMipTailOffset`, `imageMipTailSize`, and `imageMipTailStride` values are from the [VkSparseImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html) corresponding to the metadata aspect of the image, and n is a valid array layer index for the image.

`imageMipTailStride` is considered to be zero for aspects where `VkSparseImageMemoryRequirements`::`formatProperties.flags` contains [VK\_SPARSE\_IMAGE\_FORMAT\_SINGLE\_MIPTAIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html).

If `flags` does not contain [VK\_SPARSE\_MEMORY\_BIND\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlagBits.html), the binding range **must** be within the range \[0,[VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html)::`size`).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBind.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkSparseBufferMemoryBindInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseBufferMemoryBindInfo.html), [VkSparseImageOpaqueMemoryBindInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageOpaqueMemoryBindInfo.html), [VkSparseMemoryBindFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseMemoryBindFlags.html)

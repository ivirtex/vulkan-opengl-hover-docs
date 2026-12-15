[**VkPhysicalDeviceMemoryProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html) — Structure specifying physical device memory properties

The `VkPhysicalDeviceMemoryProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPhysicalDeviceMemoryProperties {
    uint32_t memoryTypeCount;
    VkMemoryType memoryTypes[VK_MAX_MEMORY_TYPES];
    uint32_t memoryHeapCount;
    VkMemoryHeap memoryHeaps[VK_MAX_MEMORY_HEAPS];
} VkPhysicalDeviceMemoryProperties;
```

## Members

- `memoryTypeCount` is the number of valid elements in the `memoryTypes` array.
- `memoryTypes` is an array of [VK\_MAX\_MEMORY\_TYPES](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_MEMORY_TYPES.html) [VkMemoryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryType.html) structures describing the *memory types* that **can** be used to access memory allocated from the heaps specified by `memoryHeaps`.
- `memoryHeapCount` is the number of valid elements in the `memoryHeaps` array.
- `memoryHeaps` is an array of [VK\_MAX\_MEMORY\_HEAPS](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_MEMORY_HEAPS.html) [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) structures describing the *memory heaps* from which memory **can** be allocated.

## Description

The `VkPhysicalDeviceMemoryProperties` structure describes a number of *memory heaps* as well as a number of *memory types* that **can** be used to access memory allocated in those heaps. Each heap describes a memory resource of a particular size, and each memory type describes a set of memory properties (e.g. host cached vs. uncached) that **can** be used with a given memory heap. Allocations using a particular memory type will consume resources from the heap indicated by that memory type’s heap index. More than one memory type **may** share each heap, and the heaps and memory types provide a mechanism to advertise an accurate size of the physical memory resources while allowing the memory to be used with a variety of different properties.

The number of memory heaps is given by `memoryHeapCount` and is less than or equal to [VK\_MAX\_MEMORY\_HEAPS](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_MEMORY_HEAPS.html). Each heap is described by an element of the `memoryHeaps` array as a [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) structure. The number of memory types available across all memory heaps is given by `memoryTypeCount` and is less than or equal to [VK\_MAX\_MEMORY\_TYPES](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_MEMORY_TYPES.html). Each memory type is described by an element of the `memoryTypes` array as a [VkMemoryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryType.html) structure.

At least one heap **must** include [VK\_MEMORY\_HEAP\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) in [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html)::`flags`. If there are multiple heaps that all have similar performance characteristics, they **may** all include [VK\_MEMORY\_HEAP\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html). In a unified memory architecture (UMA) system there is often only a single memory heap which is considered to be equally “local” to the host and to the device, and such an implementation **must** advertise the heap as device-local.

Memory contents within a tile memory heap, denoted by [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html), are only visible across the command buffers executed in a single command buffer submission batch within a [vkQueueSubmit](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit.html) or [vkQueueSubmit2](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit2.html) call. If the [VkPhysicalDeviceTileMemoryHeapPropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTileMemoryHeapPropertiesQCOM.html)::`queueSubmitBoundary` property is set, the visibility is extended across all batches in the submit call. Memory contents are discarded and made [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) after the respective submission batch or submit call. Tile memory **may** have different performance characteristics than non tile memory. Tile memory **can** be used simultaneously by command buffers in other queues without invalidating each other’s contents. Collectively, these rules define the *tile memory scope*.

> Tile memory heaps work differently than most heaps as it is allowing addressing on device cache memory. Therefore, the heap’s address space is aliased across the different queues, with each queue retaining its individual copy of the heap. The implementation takes care of any required saving and restoring of the tile memory contents.
>
> Effectively, this means that the same address in the heap in different queues has simultaneously different defined contents and the contents have a lifespan scoped to the submit or batch for that specific queue.

Each memory type returned by [vkGetPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceMemoryProperties.html) **must** have its `propertyFlags` set to one of the following values:

- 0
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_LAZILY\_ALLOCATED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) | [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_UNCACHED\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_UNCACHED\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_UNCACHED\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_UNCACHED\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_CACHED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_DEVICE\_UNCACHED\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) |\
  [VK\_MEMORY\_PROPERTY\_RDMA\_CAPABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)

There **must** be at least one memory type with both the [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) and [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) bits set in its `propertyFlags`. There **must** be at least one memory type with the [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) bit set in its `propertyFlags`. If the [`deviceCoherentMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceCoherentMemory) feature is enabled, there **must** be at least one memory type with the [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) bit set in its `propertyFlags`.

For each pair of elements **X** and **Y** returned in `memoryTypes`, **X** **must** be placed at a lower index position than **Y** if:

- the set of bit flags returned in the `propertyFlags` member of **X** is a strict subset of the set of bit flags returned in the `propertyFlags` member of **Y**; or
- the `propertyFlags` members of **X** and **Y** are equal, and **X** belongs to a memory heap with greater performance (as determined in an implementation-specific manner) ; or
- the `propertyFlags` member of **Y** includes [VK\_MEMORY\_PROPERTY\_DEVICE\_COHERENT\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) or [VK\_MEMORY\_PROPERTY\_DEVICE\_UNCACHED\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) and **X** does not

> There is no ordering requirement between **X** and **Y** elements for the case their `propertyFlags` members are not in a subset relation. That potentially allows more than one possible way to order the same set of memory types. Notice that the [list of all allowed memory property flag combinations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-device-bitmask-list) is written in a valid order. But if instead [VK\_MEMORY\_PROPERTY\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) was before [VK\_MEMORY\_PROPERTY\_HOST\_VISIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) | [VK\_MEMORY\_PROPERTY\_HOST\_COHERENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html), the list would still be in a valid order.
>
> There may be a performance penalty for using device coherent or uncached device memory types, and using these accidentally is undesirable. In order to avoid this, memory types with these properties always appear at the end of the list; but are subject to the same rules otherwise.

This ordering requirement enables applications to use a simple search loop to select the desired memory type along the lines of:

```c++
// Find a memory in `memoryTypeBitsRequirement` that includes all of `requiredProperties`
int32_t findProperties(const VkPhysicalDeviceMemoryProperties* pMemoryProperties,
                       uint32_t memoryTypeBitsRequirement,
                       VkMemoryPropertyFlags requiredProperties) {
    const uint32_t memoryCount = pMemoryProperties->memoryTypeCount;
    for (uint32_t memoryIndex = 0; memoryIndex < memoryCount; ++memoryIndex) {
        const uint32_t memoryTypeBits = (1 << memoryIndex);
        const bool isRequiredMemoryType = memoryTypeBitsRequirement & memoryTypeBits;

        const VkMemoryPropertyFlags properties =
            pMemoryProperties->memoryTypes[memoryIndex].propertyFlags;
        const bool hasRequiredProperties =
            (properties & requiredProperties) == requiredProperties;

        if (isRequiredMemoryType && hasRequiredProperties)
            return static_cast<int32_t>(memoryIndex);
    }

    // failed to find memory type
    return -1;
}

// Try to find an optimal memory type, or if it does not exist try fallback memory type
// `device` is the VkDevice
// `image` is the VkImage that requires memory to be bound
// `memoryProperties` properties as returned by vkGetPhysicalDeviceMemoryProperties
// `requiredProperties` are the property flags that must be present
// `optimalProperties` are the property flags that are preferred by the application
VkMemoryRequirements memoryRequirements;
vkGetImageMemoryRequirements(device, image, &memoryRequirements);
int32_t memoryType =
    findProperties(&memoryProperties, memoryRequirements.memoryTypeBits, optimalProperties);
if (memoryType == -1) // not found; try fallback properties
    memoryType =
        findProperties(&memoryProperties, memoryRequirements.memoryTypeBits, requiredProperties);
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html), [VkMemoryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryType.html), [VkPhysicalDeviceMemoryProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties2.html), [vkGetPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceMemoryProperties.html)

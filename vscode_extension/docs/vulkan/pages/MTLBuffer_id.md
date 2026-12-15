[**MTLBuffer_id**](https://docs.vulkan.org/refpages/latest/refpages/source/MTLBuffer_id.html) — Metal MTLBuffer type reference

The type `id<MTLBuffer>` is defined in Apple’s Metal framework, but to remove an unnecessary compile time dependency, an incomplete type definition of [MTLBuffer\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLBuffer_id.html) is provided in the Vulkan headers:

```c
// Provided by VK_EXT_metal_objects
#ifdef __OBJC__
@protocol MTLBuffer;
typedef __unsafe_unretained id<MTLBuffer> MTLBuffer_id;
#else
typedef void* MTLBuffer_id;
#endif
```

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html)

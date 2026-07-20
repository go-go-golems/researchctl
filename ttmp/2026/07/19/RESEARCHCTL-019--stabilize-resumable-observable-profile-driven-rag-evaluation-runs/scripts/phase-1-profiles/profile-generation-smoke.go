package main
import (
 "context"; "fmt"; "os"; "time"
 "github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators"
 "github.com/go-go-golems/rag-evaluation-system/pkg/ragproviders"
)
func main() {
 if len(os.Args)!=2 { panic("config") }
 ctx,cancel:=context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
 set,err:=ragproviders.Load(ctx,os.Args[1]); if err!=nil {panic(err)}; defer set.Close()
 r,err:=set.Generator.Generate(ctx,ragoperators.GenerationRequest{Kind:"representations.structured-summary", Model:"gpt-5-nano", Prompt:"ttc-summary-v1", OutputSchema:"transcript-rag-summary/v1", ParentID:"smoke", Text:"Apple trees need well-drained soil and cross-pollination."})
 if err!=nil {panic(err)}
 fmt.Printf("text=%s\ninput=%d output=%d finish=%s\n",r.Text,r.InputTokens,r.OutputTokens,r.FinishReason)
}
